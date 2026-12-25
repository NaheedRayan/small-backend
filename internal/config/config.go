// Package config loads settings from the environment.
package config

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	JWTSecret []byte
	MongoURI  string // empty means in-memory storage
	MongoDB   string
}

// Load reads .env if there is one. Real environment variables win over it.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := Config{Port: os.Getenv("PORT"), JWTSecret: []byte(os.Getenv("JWT_SECRET"))}
	cfg.MongoURI, cfg.MongoDB = os.Getenv("MONGO_URI"), os.Getenv("MONGO_DB")
	if cfg.MongoDB == "" {
		cfg.MongoDB = "small_backend"
	}
	if cfg.Port == "" {
		cfg.Port = "3000"
	}

	switch {
	case len(cfg.JWTSecret) == 0:
		log.Print("JWT_SECRET not set: using a random secret, access tokens end on restart")
		cfg.JWTSecret = make([]byte, 32)
		rand.Read(cfg.JWTSecret)
	case len(cfg.JWTSecret) < 32:
		return Config{}, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return cfg, nil
}
