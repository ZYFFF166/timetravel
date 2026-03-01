# Implementation Notes

## Summary

This project extends the original starter code with:

1. SQLite persistence for records
2. Versioned record history with `/api/v2`

---

## Objective 1: SQLite Persistence

The original in-memory implementation was replaced with `SQLiteRecordService`.

### What changed
- Added SQLite-backed storage
- Introduced a `records` table
- Kept `/api/v1` behavior unchanged
- Records now persist across server restarts

### records table
- `id`: record id
- `data`: latest JSON snapshot
- `updated_at`: timestamp of latest update

---

## Objective 2: Versioned Record History

Added version history support for records.

### What changed
- Added a `record_versions` table
- Each create/update stores a full snapshot as a new version
- Added `/api/v2` endpoints for:
  - latest record retrieval
  - historical version retrieval
  - version listing

### record_versions table
- `record_id`: record id
- `version`: version number
- `data`: full snapshot for that version
- `created_at`: timestamp for that version

---

## API Summary

### v1
- `GET /api/v1/records/{id}`
- `POST /api/v1/records/{id}`

### v2
- `GET /api/v2/records/{id}`
- `GET /api/v2/records/{id}?version={n}`
- `GET /api/v2/records/{id}/versions`
- `POST /api/v2/records/{id}`

---

## Notes

- `null` in an update payload deletes the field
- Full snapshots are stored instead of diffs to keep reads simple
- The SQLite database file is local and should not be committed

---

## Run

```bash
go run .