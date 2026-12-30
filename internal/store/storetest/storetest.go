// Package storetest gives a test its own empty database. The tests need the
// PostgreSQL of compose.test.yaml.
package storetest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"geotiff-viewer/internal/store"
)

// Config returns the settings of a new, empty schema, which is removed when the
// test ends. Without a database, the test fails: it is never skipped.
func Config(t testing.TB) store.Config {
	t.Helper()
	host := os.Getenv("TEST_DATABASE_HOST")
	if host == "" {
		t.Fatal(`TEST_DATABASE_HOST is not set: run the tests with "make test"`)
	}
	random := make([]byte, 8)
	rand.Read(random) // it never returns an error
	c := store.Config{
		Host:     host,
		User:     "viewer",
		Password: os.Getenv("TEST_DATABASE_PASSWORD"),
		Database: "viewer",
		Schema:   "test_" + hex.EncodeToString(random),
	}

	conn := Connect(t, c)
	exec := func(statement string) {
		t.Helper()
		if _, err := conn.Exec(context.Background(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	exec("CREATE SCHEMA " + c.Schema)
	// Cleanups run last in, first out: the connection is still open here.
	t.Cleanup(func() { exec("DROP SCHEMA " + c.Schema + " CASCADE") })
	return c
}

// New opens a store in a new, empty schema.
func New(t testing.TB) *store.Store {
	t.Helper()
	s, err := store.Open(context.Background(), Config(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// Connect opens a connection of the test itself, beside the store. It is closed
// when the test ends.
func Connect(t testing.TB, c store.Config) *pgx.Conn {
	t.Helper()
	cfg, err := pgx.ParseConfig("sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Host, cfg.User, cfg.Password, cfg.Database = c.Host, c.User, c.Password, c.Database
	cfg.RuntimeParams["search_path"] = c.Schema
	// Not the name that PGAPPNAME gives to the store in TestLostConnection.
	cfg.RuntimeParams["application_name"] = "storetest"
	conn, err := pgx.ConnectConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("connect to the test database: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	return conn
}
