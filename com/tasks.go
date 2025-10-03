package com

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	_ "github.com/marcboeker/go-duckdb"
)

func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("duckdb", path+"?access_mode=read_write")
	if err != nil {
		return nil, err
	}
	if err := createSchema(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func createSchema(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS samples (
  endpoint TEXT NOT NULL,
  ts BIGINT NOT NULL,
  raw JSON NOT NULL,
  PRIMARY KEY (endpoint, ts)
);

CREATE TABLE IF NOT EXISTS samples_kv (
  endpoint TEXT NOT NULL,
  ts BIGINT NOT NULL,
  key TEXT NOT NULL,
  val TEXT,
  PRIMARY KEY (endpoint, ts, key)
);
`
	_, err := db.Exec(schema)
	return err
}

func StartScheduler(ctx context.Context, db *sql.DB, cfg Config) {
	ticker := time.NewTicker(time.Duration(cfg.PollSeconds) * time.Second)
	defer ticker.Stop()

	omitSet := make(map[string]struct{}, len(cfg.Omit))
	for _, k := range cfg.Omit {
		omitSet[k] = struct{}{}
	}

	poll := func() {
		for _, ep := range cfg.Endpoints {
			if err := FetchAndInsert(ctx, db, ep, omitSet); err != nil {
				log.Printf("poll error endpoint=%s: %v", ep, err)
			}
		}
	}

	poll()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			poll()
		}
	}
}

func FetchAndInsert(ctx context.Context, db *sql.DB, endpoint string, omitSet map[string]struct{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("bad status %d: %s", resp.StatusCode, string(b))
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}

	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("json decode: %w", err)
	}

	switch t := v.(type) {
	case []any:
		for _, item := range t {
			if obj, ok := item.(map[string]any); ok {
				if err := handleObject(ctx, db, endpoint, obj, omitSet); err != nil {
					log.Printf("handle array item error: %v", err)
				}
			} else {
				ts := time.Now().Unix()
				if err := insertSample(ctx, db, endpoint, ts, data, nil); err != nil {
					log.Printf("store non-object array item error: %v", err)
				}
			}
		}
	case map[string]any:
		if err := handleObject(ctx, db, endpoint, t, omitSet); err != nil {
			return err
		}
	default:
		ts := time.Now().Unix()
		if err := insertSample(ctx, db, endpoint, ts, data, nil); err != nil {
			return err
		}
	}

	return nil
}

func handleObject(ctx context.Context, db *sql.DB, endpoint string, obj map[string]any, omitSet map[string]struct{}) error {
	ts := extractTimestamp(obj)
	if ts == 0 {
		ts = time.Now().Unix()
	}

	flat := Flatten(obj)
	for k := range flat {
		if _, omit := omitSet[k]; omit {
			delete(flat, k)
		}
	}

	raw, _ := json.Marshal(obj)
	return insertSample(ctx, db, endpoint, ts, raw, flat)
}

func extractTimestamp(obj map[string]any) int64 {
	if raw, ok := obj["timestamp"]; ok {
		switch v := raw.(type) {
		case float64:
			return int64(v)
		case int64:
			return v
		case json.Number:
			i, _ := v.Int64()
			return i
		}
	}
	return 0
}
