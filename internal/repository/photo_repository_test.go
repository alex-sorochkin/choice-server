//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"choice/internal/model"
)

func TestPhotoRepository_Create(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	p := model.Photo{
		ProductID: 1,
		UserID:    42,
		FileName:  "photo.jpg",
		FileData:  []byte("fake image data"),
		IsMain:    true,
	}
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
	if created.FileName != p.FileName {
		t.Fatalf("expected file_name %q, got %q", p.FileName, created.FileName)
	}
	if string(created.FileData) != string(p.FileData) {
		t.Fatal("file_data mismatch after create")
	}
	if !created.IsMain {
		t.Fatal("expected is_main=true")
	}
}

func TestPhotoRepository_GetByID(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	p := model.Photo{ProductID: 1, UserID: 42, FileName: "get.jpg", FileData: []byte("data"), IsMain: false}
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

func TestPhotoRepository_GetByID_NotFound(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	_, err := repo.GetByID(context.Background(), -1)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestPhotoRepository_List(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	p1, _ := repo.Create(context.Background(), model.Photo{ProductID: 10, UserID: 1, FileName: "a.jpg", FileData: []byte("a")})
	p2, _ := repo.Create(context.Background(), model.Photo{ProductID: 10, UserID: 2, FileName: "b.jpg", FileData: []byte("b")})

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), p1.ID)
		_ = repo.Delete(context.Background(), p2.ID)
	})

	photos, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(photos) < 2 {
		t.Fatalf("expected at least 2 photos, got %d", len(photos))
	}
}

func TestPhotoRepository_ListByProductID(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	const productID = int32(777)
	p1, _ := repo.Create(context.Background(), model.Photo{ProductID: productID, UserID: 1, FileName: "p1.jpg", FileData: []byte("p1")})
	p2, _ := repo.Create(context.Background(), model.Photo{ProductID: productID, UserID: 2, FileName: "p2.jpg", FileData: []byte("p2")})
	other, _ := repo.Create(context.Background(), model.Photo{ProductID: 888, UserID: 3, FileName: "other.jpg", FileData: []byte("o")})

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), p1.ID)
		_ = repo.Delete(context.Background(), p2.ID)
		_ = repo.Delete(context.Background(), other.ID)
	})

	photos, err := repo.ListByProductID(context.Background(), productID)
	if err != nil {
		t.Fatalf("ListByProductID: %v", err)
	}
	if len(photos) < 2 {
		t.Fatalf("expected at least 2 photos for product %d, got %d", productID, len(photos))
	}
	for _, ph := range photos {
		if ph.ProductID != productID {
			t.Fatalf("unexpected product_id %d in results", ph.ProductID)
		}
	}
}

func TestPhotoRepository_Update(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	created, err := repo.Create(context.Background(), model.Photo{
		ProductID: 1, UserID: 1, FileName: "before.jpg", FileData: []byte("before"), IsMain: false,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), created.ID)
	})

	created.FileName = "after.jpg"
	created.FileData = []byte("after")
	created.IsMain = true

	updated, err := repo.Update(context.Background(), *created)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.FileName != "after.jpg" {
		t.Fatalf("expected file_name %q, got %q", "after.jpg", updated.FileName)
	}
	if !updated.IsMain {
		t.Fatal("expected is_main=true after update")
	}
}

func TestPhotoRepository_Update_NotFound(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	p := model.Photo{ID: -1, ProductID: 1, UserID: 1, FileName: "nope.jpg", FileData: []byte("x")}
	_, err := repo.Update(context.Background(), p)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestPhotoRepository_Delete(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	created, err := repo.Create(context.Background(), model.Photo{
		ProductID: 1, UserID: 1, FileName: "del.jpg", FileData: []byte("delete me"),
	})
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

func TestPhotoRepository_Delete_NotFound(t *testing.T) {
	repo := NewPhotoRepository(newTestPool(t))

	err := repo.Delete(context.Background(), -1)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}
