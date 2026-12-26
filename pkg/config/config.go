package config

import (
	"errors"
	"os"
)

type Config struct {
	Port           string
	DBFile         string
	Password       string
	JWTKey         string
	HashKey        string
	AllowTestToken bool
}

func Load() (Config, error) {
	cfg := Config{
		Port:           os.Getenv("TODO_PORT"),
		DBFile:         os.Getenv("TODO_DBFILE"),
		Password:       os.Getenv("TODO_PASSWORD"),
		JWTKey:         os.Getenv("TODO_JWT_KEY"),
		HashKey:        os.Getenv("TODO_HASH_KEY"),
		AllowTestToken: os.Getenv("TODO_ALLOW_TEST_TOKEN") == "true",
	}
	if cfg.Port == "" {
		cfg.Port = "7540"
	}
	if cfg.DBFile == "" {
		cfg.DBFile = "scheduler.db"
	}
	if cfg.Password != "" {
		if len(cfg.JWTKey) < 32 || len(cfg.HashKey) < 32 {
			return cfg, errors.New("TODO_JWT_KEY and TODO_HASH_KEY must contain at least 32 bytes when TODO_PASSWORD is set")
		}
		if cfg.JWTKey == cfg.HashKey {
			return cfg, errors.New("TODO_JWT_KEY and TODO_HASH_KEY must be different")
		}
	}
	return cfg, nil
}
