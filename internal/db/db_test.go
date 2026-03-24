//go:build integration

package db

import (
	"context"
	"os"
	"testing"
)

func TestConnect_Success(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set")
	}

	pool, err := Connect(context.Background(), dsn)
	if err != nil {
		t.Fatalf("expected successful connection, got: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("ping after connect: %v", err)
	}
}

func TestConnect_InvalidDSN(t *testing.T) {
	_, err := Connect(context.Background(), "not-a-valid-dsn")
	if err == nil {
		t.Fatal("expected error for invalid DSN, got nil")
	}
}

func TestConnect_Unreachable(t *testing.T) {
	dsn := "postgres://user:pass@127.0.0.1:19999/dbname?connect_timeout=1"

	_, err := Connect(context.Background(), dsn)
	if err == nil {
		t.Fatal("expected error for unreachable host, got nil")
	}
}
