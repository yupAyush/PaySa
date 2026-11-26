package database

import (
	"database/sql"
)

func Open() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "PaySa")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}
