//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"choice/internal/model"
)

func TestCommentRepository_Create(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	c := model.Comment{UserID: 1, ProductID: 100, Comment: "Test comment"}
	created, err := repo.Create(context.Background(), c)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), created.ID)
	})

	if created.ID == 0 {
		t.Fatal("expected non-zero ID after create")
	}
	if created.Comment != c.Comment {
		t.Fatalf("expected comment %q, got %q", c.Comment, created.Comment)
	}
}

func TestCommentRepository_GetByID(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	c := model.Comment{UserID: 1, ProductID: 100, Comment: "GetByID test"}
	created, err := repo.Create(context.Background(), c)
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

func TestCommentRepository_GetByID_NotFound(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	_, err := repo.GetByID(context.Background(), -1)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestCommentRepository_List(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	c1, _ := repo.Create(context.Background(), model.Comment{UserID: 1, ProductID: 200, Comment: "First"})
	c2, _ := repo.Create(context.Background(), model.Comment{UserID: 2, ProductID: 200, Comment: "Second"})

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), c1.ID)
		_ = repo.Delete(context.Background(), c2.ID)
	})

	comments, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(comments) < 2 {
		t.Fatalf("expected at least 2 comments, got %d", len(comments))
	}
}

func TestCommentRepository_ListByProductID(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	const productID = int64(999)
	c1, _ := repo.Create(context.Background(), model.Comment{UserID: 1, ProductID: productID, Comment: "P comment 1"})
	c2, _ := repo.Create(context.Background(), model.Comment{UserID: 2, ProductID: productID, Comment: "P comment 2"})
	other, _ := repo.Create(context.Background(), model.Comment{UserID: 3, ProductID: 998, Comment: "Other product"})

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), c1.ID)
		_ = repo.Delete(context.Background(), c2.ID)
		_ = repo.Delete(context.Background(), other.ID)
	})

	comments, err := repo.ListByProductID(context.Background(), productID)
	if err != nil {
		t.Fatalf("ListByProductID: %v", err)
	}
	if len(comments) < 2 {
		t.Fatalf("expected at least 2 comments for product %d, got %d", productID, len(comments))
	}
	for _, c := range comments {
		if c.ProductID != productID {
			t.Fatalf("unexpected product_id %d in results", c.ProductID)
		}
	}
}

func TestCommentRepository_Update(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	created, err := repo.Create(context.Background(), model.Comment{UserID: 1, ProductID: 100, Comment: "Before"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), created.ID)
	})

	created.Comment = "After"
	updated, err := repo.Update(context.Background(), *created)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Comment != "After" {
		t.Fatalf("expected comment %q, got %q", "After", updated.Comment)
	}
}

func TestCommentRepository_Update_NotFound(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	c := model.Comment{ID: -1, UserID: 1, ProductID: 1, Comment: "Nope"}
	_, err := repo.Update(context.Background(), c)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestCommentRepository_Delete(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	created, err := repo.Create(context.Background(), model.Comment{UserID: 1, ProductID: 100, Comment: "To delete"})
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

func TestCommentRepository_Delete_NotFound(t *testing.T) {
	repo := NewCommentRepository(newTestPool(t))

	err := repo.Delete(context.Background(), -1)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}
