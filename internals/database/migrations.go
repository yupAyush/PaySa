package database

import (
	"database/sql"
)

func Migrate(db *sql.DB) error {

	query := `CREATE TABLE IF NOT EXISTS payments (
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   idempotency_key TEXT NOT NULL UNIQUE,
	   amount INTEGER NOT NULL,
	   created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	   status TEXT NOT NULL DEFAULT 'PENDING'
	   CHECK(status IN('PENDING','SUCCESS','FAILED','EXPIRED')),
	   expired_at DATETIME NOT NULL DEFAULT(datetime('now','+15 minutes'))

	)`

	_, err := db.Exec(query)

	return err
}
