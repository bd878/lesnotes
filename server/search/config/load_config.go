package config

import (
	"encoding/json"
	"os"
)

func Load(configPath string) Config {
	f, err := os.Open(configPath)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var cfg Config
	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		panic(err)
	}

	// Older service configs point to the inbox history, where version 1 has a different meaning.
	if cfg.GooseTableName == "" || cfg.GooseTableName == "search_stream_goose_db_version" {
		cfg.GooseTableName = "search_goose_db_version"
	}

	return cfg
}
