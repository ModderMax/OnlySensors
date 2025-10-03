package com

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Database    string   `toml:"database"`
	PollSeconds int      `toml:"poll_seconds"`
	Endpoints   []string `toml:"endpoints"`
	Omit        []string `toml:"omit"`
}

func LoadConfig(path string) (Config, error) {
	var c Config
	if _, err := os.Stat(path); err != nil {
		return c, fmt.Errorf("config file not found at %s: %w", path, err)
	}
	if _, err := toml.DecodeFile(path, &c); err != nil {
		return c, fmt.Errorf("decode toml: %w", err)
	}
	if c.Database == "" {
		c.Database = "./data.duckdb"
	}
	if c.PollSeconds <= 0 {
		c.PollSeconds = 10
	}
	return c, nil
}

func (c Config) Redacted() Config { return c }
