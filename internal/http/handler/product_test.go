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

// mockProductStore — тестовая реализация ProductStore.
type mockProductStore struct {
	createFn  func(ctx context.Context, p model.Product) (*model.Product, error)
	getByIDFn func(ctx context.Context, id int64) (*model.Product, error)
	listFn    func(ctx context.Context) ([]model.Product, error)
	updateFn  func(ctx context.Context, p model.Product) (*model.Product, error)
	deleteFn  func(ctx context.Context, id int64) error
}

func (m *mockProductStore) Create(ctx context.Context, p model.Product) (*model.Product, error) {
	return m.createFn(ctx, p)
}

func (m *mockProductStore) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockProductStore) List(ctx context.Context) ([]model.Product, error) {
	return m.listFn(ctx)
}

func (m *mockProductStore) Update(ctx context.Context, p model.Product) (*model.Product, error) {
	return m.updateFn(ctx, p)
}

func (m *mockProductStore) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

var sampleProduct = model.Product{
	ID:          1,
	Code:        "PROD-001",
	Name:        "Test Product",
	Rate:        4.5,
	IsModerated: false,
}

func newTestHandler(store ProductStore) *ProductHandler {
	return NewProductHandler(store, zap.NewNop())
}

// --- Create ---

func TestProductHandler_Create_OK(t *testing.T) {
	store := &mockProductStore{
		createFn: func(_ context.Context, p model.Product) (*model.Product, error) {
			if p.Code != "PROD-001" {
				t.Fatalf("expected Code %q, got %q", "PROD-001", p.Code)
			}
			if p.Name != "Test Product" {
				t.Fatalf("expected Name %q, got %q", "Test Product", p.Name)
			}
			if p.Rate != 4.5 {
				t.Fatalf("expected Rate 4.5, got %v", p.Rate)
			}
			if p.IsModerated != true {
				t.Fatalf("expected IsModerated true, got %v", p.IsModerated)
			}

			p.ID = 1
			return &p, nil
		},
	}

	body, _ := json.Marshal(map[string]any{
		"code": "PROD-001",
		"name": "Test Product",
		"rate": 4.5,
		// `comment` и `last_sync_at` отсутствуют в ProductCreateRequest — игнорируются.
		"comment":      "this must be ignored",
		"last_sync_at": 1700000000,
		"is_moderated": true,
	})

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	newTestHandler(store).Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, rr.Code)
	}

	var resp model.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != 1 {
		t.Fatalf("expected ID 1, got %d", resp.ID)
	}
	if resp.Code != "PROD-001" {
		t.Fatalf("expected Code %q, got %q", "PROD-001", resp.Code)
	}
	if resp.Name != "Test Product" {
		t.Fatalf("expected Name %q, got %q", "Test Product", resp.Name)
	}
	if resp.Rate != 4.5 {
		t.Fatalf("expected Rate 4.5, got %v", resp.Rate)
	}
	if resp.IsModerated != true {
		t.Fatalf("expected IsModerated true, got %v", resp.IsModerated)
	}
}

func TestProductHandler_Create_InvalidBody(t *testing.T) {
	store := &mockProductStore{}
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader([]byte("not json")))
	rr := httptest.NewRecorder()

	newTestHandler(store).Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestProductHandler_Create_StoreError(t *testing.T) {
	store := &mockProductStore{
		createFn: func(_ context.Context, _ model.Product) (*model.Product, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	body, _ := json.Marshal(map[string]any{"code": "X", "name": "Y", "rate": 1.0})
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	newTestHandler(store).Create(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

func TestProductHandler_Create_NoLastSyncAt(t *testing.T) {
	store := &mockProductStore{
		createFn: func(_ context.Context, p model.Product) (*model.Product, error) {
			if p.LastSyncAt != nil {
				t.Fatalf("expected LastSyncAt nil, got %v", p.LastSyncAt)
			}
			p.ID = 2
			return &p, nil
		},
	}

	body, _ := json.Marshal(map[string]any{
		"code": "PROD-002",
		"name": "Новый продукт",
		"rate": 3.0,
		// last_sync_at намеренно отсутствует — optional поле в ProductCreateRequest
		"is_moderated": true,
	})

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	newTestHandler(store).Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, rr.Code)
	}

	var resp model.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.LastSyncAt != nil {
		t.Fatalf("expected LastSyncAt nil in response, got %v", resp.LastSyncAt)
	}
}

// --- List ---

func TestProductHandler_List_OK(t *testing.T) {
	store := &mockProductStore{
		listFn: func(_ context.Context) ([]model.Product, error) {
			return []model.Product{sampleProduct}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rr := httptest.NewRecorder()

	newTestHandler(store).List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var products []model.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &products); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}
}

func TestProductHandler_List_Empty(t *testing.T) {
	store := &mockProductStore{
		listFn: func(_ context.Context) ([]model.Product, error) {
			return nil, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rr := httptest.NewRecorder()

	newTestHandler(store).List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var products []model.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &products); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if products == nil {
		t.Fatal("expected empty slice, got nil")
	}
}

func TestProductHandler_List_StoreError(t *testing.T) {
	store := &mockProductStore{
		listFn: func(_ context.Context) ([]model.Product, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rr := httptest.NewRecorder()

	newTestHandler(store).List(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

// --- GetByID ---

func TestProductHandler_GetByID_OK(t *testing.T) {
	store := &mockProductStore{
		getByIDFn: func(_ context.Context, id int64) (*model.Product, error) {
			p := sampleProduct
			p.ID = id
			return &p, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestHandler(store).GetByID(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestProductHandler_GetByID_NotFound(t *testing.T) {
	store := &mockProductStore{
		getByIDFn: func(_ context.Context, _ int64) (*model.Product, error) {
			return nil, pgx.ErrNoRows
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/99", nil)
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	newTestHandler(store).GetByID(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestProductHandler_GetByID_InvalidID(t *testing.T) {
	store := &mockProductStore{}

	req := httptest.NewRequest(http.MethodGet, "/products/abc", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	newTestHandler(store).GetByID(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// --- Update ---

func TestProductHandler_Update_OK(t *testing.T) {
	store := &mockProductStore{
		updateFn: func(_ context.Context, p model.Product) (*model.Product, error) {
			return &p, nil
		},
	}

	body, _ := json.Marshal(map[string]any{"code": "X", "name": "Y", "rate": 1.0})
	req := httptest.NewRequest(http.MethodPut, "/products/1", bytes.NewReader(body))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestHandler(store).Update(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestProductHandler_Update_NotFound(t *testing.T) {
	store := &mockProductStore{
		updateFn: func(_ context.Context, _ model.Product) (*model.Product, error) {
			return nil, pgx.ErrNoRows
		},
	}

	body, _ := json.Marshal(map[string]any{"code": "X", "name": "Y", "rate": 1.0})
	req := httptest.NewRequest(http.MethodPut, "/products/99", bytes.NewReader(body))
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	newTestHandler(store).Update(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestProductHandler_Update_InvalidID(t *testing.T) {
	store := &mockProductStore{}

	body, _ := json.Marshal(map[string]any{"code": "X"})
	req := httptest.NewRequest(http.MethodPut, "/products/abc", bytes.NewReader(body))
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	newTestHandler(store).Update(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestProductHandler_Update_InvalidBody(t *testing.T) {
	store := &mockProductStore{}

	req := httptest.NewRequest(http.MethodPut, "/products/1", bytes.NewReader([]byte("not json")))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestHandler(store).Update(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// --- Delete ---

func TestProductHandler_Delete_OK(t *testing.T) {
	store := &mockProductStore{
		deleteFn: func(_ context.Context, _ int64) error {
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	newTestHandler(store).Delete(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d", http.StatusNoContent, rr.Code)
	}
}

func TestProductHandler_Delete_NotFound(t *testing.T) {
	store := &mockProductStore{
		deleteFn: func(_ context.Context, _ int64) error {
			return pgx.ErrNoRows
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/products/99", nil)
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	newTestHandler(store).Delete(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestProductHandler_Delete_InvalidID(t *testing.T) {
	store := &mockProductStore{}

	req := httptest.NewRequest(http.MethodDelete, "/products/abc", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	newTestHandler(store).Delete(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}
