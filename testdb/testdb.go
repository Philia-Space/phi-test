// Package testdb provides PostgreSQL test database helpers using testcontainers.
package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// Config holds test database configuration.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// DefaultConfig returns sensible defaults for local PostgreSQL.
func DefaultConfig() Config {
	return Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "postgres",
		DBName:   "test_db",
		SSLMode:  "disable",
	}
}

// DSN returns a PostgreSQL connection string.
func (c Config) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

// Open connects to a PostgreSQL database.
func Open(cfg Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// ResetDB drops and recreates a database for clean test state.
func ResetDB(cfg Config, schema string) (*sql.DB, error) {
	// Connect to postgres db to manage the target database
	adminCfg := cfg
	adminCfg.DBName = "postgres"

	adminDB, err := Open(adminCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to admin db: %w", err)
	}
	defer adminDB.Close()

	// Drop existing test database
	_, err = adminDB.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", cfg.DBName))
	if err != nil {
		return nil, fmt.Errorf("failed to drop database: %w", err)
	}

	// Create fresh test database
	_, err = adminDB.Exec(fmt.Sprintf("CREATE DATABASE %s", cfg.DBName))
	if err != nil {
		return nil, fmt.Errorf("failed to create database: %w", err)
	}

	// Connect to the new test database
	db, err := Open(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to test db: %w", err)
	}

	// Apply schema
	if schema != "" {
		if _, err := db.Exec(schema); err != nil {
			db.Close()
			return nil, fmt.Errorf("failed to apply schema: %w", err)
		}
	}

	return db, nil
}

// TruncateTables truncates all tables in the database (for test cleanup).
func TruncateTables(db *sql.DB, tables ...string) error {
	for _, table := range tables {
		if _, err := db.Exec(fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table)); err != nil {
			return fmt.Errorf("failed to truncate %s: %w", table, err)
		}
	}
	return nil
}

// MustOpen connects to a database or panics.
func MustOpen(cfg Config) *sql.DB {
	db, err := Open(cfg)
	if err != nil {
		panic(fmt.Sprintf("testdb: failed to open database: %v", err))
	}
	return db
}

// MustResetDB resets a database or panics.
func MustResetDB(cfg Config, schema string) *sql.DB {
	db, err := ResetDB(cfg, schema)
	if err != nil {
		panic(fmt.Sprintf("testdb: failed to reset database: %v", err))
	}
	return db
}
