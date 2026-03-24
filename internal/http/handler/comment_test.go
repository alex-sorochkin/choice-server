package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"choice/internal/model"
)

// mockCommentStore — тестовая реализация CommentStore.
type mockCommentStore struct {
	createFn          func(ctx context.Context, c model.Comment) (*model.Comment, error)
	getByIDFn         func(ctx context.Context, id int64) (*model.Comment, error)
	listFn            func(ctx context.Context) ([]model.Comment, error)
	listByProductIDFn func(ctx context.Context, productID int64) ([]model.Comment, error)
	updateFn          func(ctx context.Context, c model.Comment) (*model.Comment, error)
	deleteFn          func(ctx context.Context, id int64) error
}

func (m *mockCommentStore) Create(ctx context.Context, c model.Comment) (*model.Comment, error) {
	return m.createFn(ctx, c)
}

func (m *mockCommentStore) GetByID(ctx context.Context, id int64) (*model.Comment, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockCommentStore) List(ctx context.Context) ([]model.Comment, error) {
	return m.listFn(ctx)
}

func (m *mockCommentStore) ListByProductID(ctx context.Context, productID int64) ([]model.Comment, error) {
	return m.listByProductIDFn(ctx, productID)
}

func (m *mockCommentStore) Update(ctx context.Context, c model.Comment) (*model.Comment, error) {
	return m.updateFn(ctx, c)
}

func (m *mockCommentStore) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

var sampleComment = model.Comment{
	ID:        1,
	UserID:    42,
	ProductID: 10,
	Comment:   "Great product!",
}

func newTestCommentHandler(store CommentStore) *CommentHandler {
	return NewCommentHandler(store, zap.NewNop())
}

// --- Create ---

func TestCommentHandler_Create_OK(t *testing.T) {
	store := &mockCommentStore{
		createFn: func(_ context.Context, c model.Comment) (*model.Comment, error) {
			c.ID = 1
			return &c, nil
		},
	}

	body, _ := json.Marshal(map[string]any{
		"user_id":    42,
		"product_id": 10,
		"comment":    "Great product!",
	})

	req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, rr.Code)
	}

	var resp model.Comment
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != 1 {
		t.Fatalf("expected ID 1, got %d", resp.ID)
	}
}

func TestCommentHandler_Create_InvalidBody(t *testing.T) {
	store := &mockCommentStore{}
	req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewReader([]byte("not json")))
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCommentHandler_Create_StoreError(t *testing.T) {
	store := &mockCommentStore{
		createFn: func(_ context.Context, _ model.Comment) (*model.Comment, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	body, _ := json.Marshal(map[string]any{"user_id": 1, "product_id": 2, "comment": "x"})
	req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Create(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

// --- List ---

func TestCommentHandler_List_OK(t *testing.T) {
	store := &mockCommentStore{
		listFn: func(_ context.Context) ([]model.Comment, error) {
			return []model.Comment{sampleComment}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/comments", nil)
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var comments []model.Comment
	if err := json.Unmarshal(rr.Body.Bytes(), &comments); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(comments))
	}
}

func TestCommentHandler_List_Empty(t *testing.T) {
	store := &mockCommentStore{
		listFn: func(_ context.Context) ([]model.Comment, error) {
			return nil, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/comments", nil)
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var comments []model.Comment
	if err := json.Unmarshal(rr.Body.Bytes(), &comments); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if comments == nil {
		t.Fatal("expected empty slice, got nil")
	}
}

func TestCommentHandler_List_StoreError(t *testing.T) {
	store := &mockCommentStore{
		listFn: func(_ context.Context) ([]model.Comment, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/comments", nil)
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).List(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

// --- GetByID ---

func TestCommentHandler_GetByID_OK(t *testing.T) {
	store := &mockCommentStore{
		getByIDFn: func(_ context.Context, id int64) (*model.Comment, error) {
			c := sampleComment
			c.ID = id
			return &c, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/comments/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).GetByID(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestCommentHandler_GetByID_NotFound(t *testing.T) {
	store := &mockCommentStore{
		getByIDFn: func(_ context.Context, _ int64) (*model.Comment, error) {
			return nil, pgx.ErrNoRows
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/comments/99", nil)
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).GetByID(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestCommentHandler_GetByID_InvalidID(t *testing.T) {
	store := &mockCommentStore{}

	req := httptest.NewRequest(http.MethodGet, "/comments/abc", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).GetByID(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// --- ListByProduct ---

func TestCommentHandler_ListByProduct_OK(t *testing.T) {
	store := &mockCommentStore{
		listByProductIDFn: func(_ context.Context, productID int64) ([]model.Comment, error) {
			c := sampleComment
			c.ProductID = productID
			return []model.Comment{c}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/10/comments", nil)
	req.SetPathValue("id", "10")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).ListByProduct(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var comments []model.Comment
	if err := json.Unmarshal(rr.Body.Bytes(), &comments); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(comments))
	}
}

func TestCommentHandler_ListByProduct_InvalidID(t *testing.T) {
	store := &mockCommentStore{}

	req := httptest.NewRequest(http.MethodGet, "/products/abc/comments", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).ListByProduct(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCommentHandler_ListByProduct_StoreError(t *testing.T) {
	store := &mockCommentStore{
		listByProductIDFn: func(_ context.Context, _ int64) ([]model.Comment, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/10/comments", nil)
	req.SetPathValue("id", "10")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).ListByProduct(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

// --- Update ---

func TestCommentHandler_Update_OK(t *testing.T) {
	store := &mockCommentStore{
		updateFn: func(_ context.Context, c model.Comment) (*model.Comment, error) {
			return &c, nil
		},
	}

	body, _ := json.Marshal(map[string]any{"user_id": 1, "product_id": 2, "comment": "updated"})
	req := httptest.NewRequest(http.MethodPut, "/comments/1", bytes.NewReader(body))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Update(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestCommentHandler_Update_NotFound(t *testing.T) {
	store := &mockCommentStore{
		updateFn: func(_ context.Context, _ model.Comment) (*model.Comment, error) {
			return nil, pgx.ErrNoRows
		},
	}

	body, _ := json.Marshal(map[string]any{"user_id": 1, "product_id": 2, "comment": "x"})
	req := httptest.NewRequest(http.MethodPut, "/comments/99", bytes.NewReader(body))
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Update(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestCommentHandler_Update_InvalidID(t *testing.T) {
	store := &mockCommentStore{}

	body, _ := json.Marshal(map[string]any{"comment": "x"})
	req := httptest.NewRequest(http.MethodPut, "/comments/abc", bytes.NewReader(body))
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Update(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCommentHandler_Update_InvalidBody(t *testing.T) {
	store := &mockCommentStore{}

	req := httptest.NewRequest(http.MethodPut, "/comments/1", bytes.NewReader([]byte("not json")))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Update(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// --- Delete ---

func TestCommentHandler_Delete_OK(t *testing.T) {
	store := &mockCommentStore{
		deleteFn: func(_ context.Context, _ int64) error {
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/comments/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Delete(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d", http.StatusNoContent, rr.Code)
	}
}

func TestCommentHandler_Delete_NotFound(t *testing.T) {
	store := &mockCommentStore{
		deleteFn: func(_ context.Context, _ int64) error {
			return pgx.ErrNoRows
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/comments/99", nil)
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Delete(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestCommentHandler_Delete_InvalidID(t *testing.T) {
	store := &mockCommentStore{}

	req := httptest.NewRequest(http.MethodDelete, "/comments/abc", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	newTestCommentHandler(store).Delete(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}
