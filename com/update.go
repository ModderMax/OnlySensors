package com

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

func insertSample(ctx context.Context, db *sql.DB, endpoint string, ts int64, rawJSON []byte, flat map[string]string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO samples (endpoint, ts, raw) VALUES (?, ?, ?);`,
		endpoint, ts, json.RawMessage(rawJSON),
	); err != nil {
		return fmt.Errorf("insert samples: %w", err)
	}

	if len(flat) > 0 {
		stmt, err := tx.PrepareContext(ctx,
			`INSERT OR REPLACE INTO samples_kv (endpoint, ts, key, val) VALUES (?, ?, ?, ?);`)
		if err != nil {
			return fmt.Errorf("prepare kv: %w", err)
		}
		defer stmt.Close()

		for k, v := range flat {
			if _, err := stmt.ExecContext(ctx, endpoint, ts, k, v); err != nil {
				return fmt.Errorf("insert kv: %w", err)
			}
		}
	}

	return tx.Commit()
}
