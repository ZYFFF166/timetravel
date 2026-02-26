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

	schema := `
	CREATE TABLE IF NOT EXISTS records (
		id INTEGER PRIMARY KEY,
		data TEXT NOT NULL,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`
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