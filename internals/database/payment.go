package database

import (
	"context"
	"database/sql"
)

func InsertPayment(
	ctx context.Context,
	db *sql.DB,
	key string,
	amount int64,
) (int64, error) {
	const query = `INSERT INTO payments (idempotency_key, amount)
 VALUES (?, ?) ON CONFLICT(idempotency_key) DO NOTHING RETURNING id`
	var id int64
	err := db.QueryRowContext(ctx, query, key, amount).Scan(&id)
	return id, err
}
