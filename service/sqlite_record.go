package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"

	"github.com/rainbowmga/timetravel/entity"
)

type SQLiteRecordService struct {
	db *sql.DB
}

func NewSQLiteRecordService(dbPath string) (*SQLiteRecordService, error) {
	// Connect db
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	/* Part 1
	schema := `
	CREATE TABLE IF NOT EXISTS records (
		id INTEGER PRIMARY KEY,
		data TEXT NOT NULL,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`
	*/

	/* Part 2 for version service */
		schema := `
	CREATE TABLE IF NOT EXISTS records (
		id INTEGER PRIMARY KEY,
		data TEXT NOT NULL,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS record_versions (
		record_id INTEGER NOT NULL,
		version INTEGER NOT NULL,
		data TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (record_id, version)
	);

	CREATE INDEX IF NOT EXISTS idx_record_versions_record_id
	ON record_versions(record_id);
	`
	/* Part 2 for version service */

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}

	return &SQLiteRecordService{db: db}, nil
}

func (s *SQLiteRecordService) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLiteRecordService) GetRecord(ctx context.Context, id int) (entity.Record, error) {
	if id <= 0 {
		return entity.Record{}, ErrRecordIDInvalid
	}

	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT data FROM records WHERE id = ?`, id).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// No id found
			return entity.Record{}, ErrRecordDoesNotExist
		}
		return entity.Record{}, err
	}

	var data map[string]string
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return entity.Record{}, fmt.Errorf("unmarshal record data: %w", err)
	}

	return entity.Record{
		ID:   id,
		Data: data,
	}, nil
}
/* Objective 1 
func (s *SQLiteRecordService) CreateRecord(ctx context.Context, record entity.Record) error {
	id := record.ID
	if id <= 0 {
		return ErrRecordIDInvalid
	}

	// Ensure data not nil
	data := record.Data
	if data == nil {
		data = map[string]string{}
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal record data: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO records (id, data, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
	`, id, string(payload))
	if err != nil {
		// SQLite primary key conflict
		if containsUniqueConstraintError(err) {
			return ErrRecordAlreadyExists
		}
		return err
	}

	return nil
}
*/
func (s *SQLiteRecordService) CreateRecord(ctx context.Context, record entity.Record) error {
	id := record.ID
	if id <= 0 {
		return ErrRecordIDInvalid
	}

	data := record.Data
	if data == nil {
		data = map[string]string{}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existingID int
	err = tx.QueryRowContext(ctx, `SELECT id FROM records WHERE id = ?`, id).Scan(&existingID)
	if err == nil {
		return ErrRecordAlreadyExists
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if err := s.saveNewVersionTx(ctx, tx, id, data); err != nil {
		return err
	}

	return tx.Commit()
}

/* Objective 1 
func (s *SQLiteRecordService) UpdateRecord(ctx context.Context, id int, updates map[string]*string) (entity.Record, error) {
	if id <= 0 {
		return entity.Record{}, ErrRecordIDInvalid
	}

	record, err := s.GetRecord(ctx, id)
	if err != nil {
		return entity.Record{}, err
	}

	if record.Data == nil {
		record.Data = map[string]string{}
	}

	// merge patch（null => delete）
	for key, value := range updates {
		if value == nil {
			delete(record.Data, key)
		} else {
			record.Data[key] = *value
		}
	}

	payload, err := json.Marshal(record.Data)
	if err != nil {
		return entity.Record{}, fmt.Errorf("marshal updated record data: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
		UPDATE records
		SET data = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, string(payload), id)
	if err != nil {
		return entity.Record{}, err
	}

	return record.Copy(), nil
}
*/

func (s *SQLiteRecordService) UpdateRecord(ctx context.Context, id int, updates map[string]*string) (entity.Record, error) {
	if id <= 0 {
		return entity.Record{}, ErrRecordIDInvalid
	}

	record, err := s.GetRecord(ctx, id)
	if err != nil {
		return entity.Record{}, err
	}

	if record.Data == nil {
		record.Data = map[string]string{}
	}

	for key, value := range updates {
		if value == nil {
			delete(record.Data, key)
		} else {
			record.Data[key] = *value
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.Record{}, err
	}
	defer tx.Rollback()

	if err := s.saveNewVersionTx(ctx, tx, id, record.Data); err != nil {
		return entity.Record{}, err
	}

	if err := tx.Commit(); err != nil {
		return entity.Record{}, err
	}

	return record.Copy(), nil
}

func containsUniqueConstraintError(err error) bool {
	// check error was caused by a unique constraint violation
	msg := err.Error()
	return contains(msg, "UNIQUE constraint failed") || contains(msg, "constraint failed")
}

func contains(s, sub string) bool {
	//check substring contains key words
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	n, m := len(s), len(sub)
	if m == 0 {
		return 0
	}
	if m > n {
		return -1
	}
	for i := 0; i <= n-m; i++ {
		ok := true
		for j := 0; j < m; j++ {
			if s[i+j] != sub[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}
/* Return the latest version number. If no version, return 0 */
func (s *SQLiteRecordService) getLatestVersionTx(ctx context.Context, tx *sql.Tx, id int) (int, error) {
	var version int
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(version), 0)
		FROM record_versions
		WHERE record_id = ?
	`, id).Scan(&version)
	if err != nil {
		return 0, err
	}
	return version, nil
}
/* Adding version */
func (s *SQLiteRecordService) saveNewVersionTx(
	ctx context.Context,
	tx *sql.Tx,
	id int,
	data map[string]string,
) error {
	if data == nil {
		data = map[string]string{}
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal record data: %w", err)
	}

	latestVersion, err := s.getLatestVersionTx(ctx, tx, id)
	if err != nil {
		return fmt.Errorf("get latest version: %w", err)
	}

	newVersion := latestVersion + 1

	_, err = tx.ExecContext(ctx, `
		INSERT INTO record_versions (record_id, version, data, created_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`, id, newVersion, string(payload))
	if err != nil {
		return fmt.Errorf("insert record version: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO records (id, data, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			data = excluded.data,
			updated_at = CURRENT_TIMESTAMP
	`, id, string(payload))
	if err != nil {
		return fmt.Errorf("upsert latest record: %w", err)
	}

	return nil
}

func (s *SQLiteRecordService) GetRecordVersion(ctx context.Context, id int, version int) (entity.Record, error) {
	if id <= 0 {
		return entity.Record{}, ErrRecordIDInvalid
	}
	if version <= 0 {
		return entity.Record{}, ErrRecordDoesNotExist
	}

	var raw string
	err := s.db.QueryRowContext(ctx, `
		SELECT data
		FROM record_versions
		WHERE record_id = ? AND version = ?
	`, id, version).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Record{}, ErrRecordDoesNotExist
		}
		return entity.Record{}, err
	}

	var data map[string]string
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return entity.Record{}, fmt.Errorf("unmarshal version data: %w", err)
	}

	if data == nil {
		data = map[string]string{}
	}

	return entity.Record{
		ID:   id,
		Data: data,
	}, nil
}

func (s *SQLiteRecordService) ListRecordVersions(ctx context.Context, id int) ([]entity.RecordVersionMeta, error) {
	if id <= 0 {
		return nil, ErrRecordIDInvalid
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT version, created_at
		FROM record_versions
		WHERE record_id = ?
		ORDER BY version ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	versions := []entity.RecordVersionMeta{}
	for rows.Next() {
		var meta entity.RecordVersionMeta
		if err := rows.Scan(&meta.Version, &meta.CreatedAt); err != nil {
			return nil, err
		}
		versions = append(versions, meta)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return versions, nil
}