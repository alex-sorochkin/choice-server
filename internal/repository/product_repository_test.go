//go:build integration

package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"choice/internal/model"
)

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("ping: %v", err)
	}

	t.Cleanup(pool.Close)
	return pool
}

func TestProductRepository_Create(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	p := model.Product{Code: "TEST-CREATE", Name: "Create Test", Rate: 1.0}
	created, err := repo.Create(context.Background(), p)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), created.ID)
	})

	if created.ID == 0 {
		t.Fatal("expected non-zero ID after create")
	}
	if created.Code != p.Code {
		t.Fatalf("expected code %q, got %q", p.Code, created.Code)
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	p := model.Product{Code: "TEST-GETBYID", Name: "GetByID Test", Rate: 2.0}
	created, err := repo.Create(context.Background(), p)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), created.ID)
	})

	got, err := repo.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("expected ID %d, got %d", created.ID, got.ID)
	}
}

func TestProductRepository_GetByID_NotFound(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	_, err := repo.GetByID(context.Background(), -1)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestProductRepository_List(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	p1, _ := repo.Create(context.Background(), model.Product{Code: "LIST-1", Name: "List 1", Rate: 1.0})
	p2, _ := repo.Create(context.Background(), model.Product{Code: "LIST-2", Name: "List 2", Rate: 2.0})

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), p1.ID)
		_ = repo.Delete(context.Background(), p2.ID)
	})

	products, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(products) < 2 {
		t.Fatalf("expected at least 2 products, got %d", len(products))
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	created, err := repo.Create(context.Background(), model.Product{Code: "TEST-UPD", Name: "Before", Rate: 1.0})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), created.ID)
	})

	created.Name = "After"
	created.Rate = 9.9
	updated, err := repo.Update(context.Background(), *created)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "After" {
		t.Fatalf("expected name %q, got %q", "After", updated.Name)
	}
	if updated.Rate != 9.9 {
		t.Fatalf("expected rate 9.9, got %f", updated.Rate)
	}
}

func TestProductRepository_Update_NotFound(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	p := model.Product{ID: -1, Code: "NOPE", Name: "Nope", Rate: 1.0}
	_, err := repo.Update(context.Background(), p)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	created, err := repo.Create(context.Background(), model.Product{Code: "TEST-DEL", Name: "Delete Test", Rate: 1.0})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := repo.Delete(context.Background(), created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = repo.GetByID(context.Background(), created.ID)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows after delete, got %v", err)
	}
}

func TestProductRepository_Delete_NotFound(t *testing.T) {
	repo := NewProductRepository(newTestPool(t))

	err := repo.Delete(context.Background(), -1)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}
