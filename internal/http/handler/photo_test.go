package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"choice/internal/model"
)

// mockPhotoStore — тестовая реализация PhotoStore.
type mockPhotoStore struct {
	createFn          func(ctx context.Context, p model.Photo) (*model.Photo, error)
	getByIDFn         func(ctx context.Context, id int64) (*model.Photo, error)
	listFn            func(ctx context.Context) ([]model.Photo, error)
	listByProductIDFn func(ctx context.Context, productID int32) ([]model.Photo, error)
	updateFn          func(ctx context.Context, p model.Photo) (*model.Photo, error)
	deleteFn          func(ctx context.Context, id int64) error
}

func (m *mockPhotoStore) Create(ctx context.Context, p model.Photo) (*model.Photo, error) {
	return m.createFn(ctx, p)
}

func (m *mockPhotoStore) GetByID(ctx context.Context, id int64) (*model.Photo, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockPhotoStore) List(ctx context.Context) ([]model.Photo, error) {
	return m.listFn(ctx)
}

func (m *mockPhotoStore) ListByProductID(ctx context.Context, productID int32) ([]model.Photo, error) {
	return m.listByProductIDFn(ctx, productID)
}

func (m *mockPhotoStore) Update(ctx context.Context, p model.Photo) (*model.Photo, error) {
	return m.updateFn(ctx, p)
}

func (m *mockPhotoStore) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

var samplePhoto = model.Photo{
	ID:        1,
	ProductID: 10,
	UserID:    42,
	FileName:  "sample.jpg",
	FileData:  []byte("fake image bytes"),
	IsMain:    true,
}

// newMultipartRequest создаёт multipart/form-data запрос с полями формы и файлом.
func newMultipartRequest(t *testing.T, method, url string, productID, userID int, isMain bool, fileName string, fileData []byte) *http.Request {
	t.Helper()

	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	_ = w.WriteField("product_id", fmt.Sprintf("%d", productID))
	_ = w.WriteField("user_id", fmt.Sprintf("%d", userID))
	_ = w.WriteField("is_main", fmt.Sprintf("%t", isMain))

	fw, err := w.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = fw.Write(fileData)
	w.Close()

	req := httptest.NewRequest(method, url, &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

// --- Create ---

func TestPhotoHandler_Create_OK(t *testing.T) {
	store := &mockPhotoStore{
		createFn: func(_ context.Context, p model.Photo) (*model.Photo, error) {
			p.ID = 1
			return &p, nil
		},
	}

	req := newMultipartRequest(t, http.MethodPost, "/photos", 10, 42, true, "photo.jpg", []byte("data"))
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var resp model.Photo
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != 1 {
		t.Fatalf("expected ID 1, got %d", resp.ID)
	}
}

func TestPhotoHandler_Create_MissingFile(t *testing.T) {
	store := &mockPhotoStore{}

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("product_id", "10")
	_ = w.WriteField("user_id", "42")
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/photos", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestPhotoHandler_Create_InvalidProductID(t *testing.T) {
	store := &mockPhotoStore{}

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("product_id", "abc")
	_ = w.WriteField("user_id", "42")
	fw, _ := w.CreateFormFile("file", "f.jpg")
	_, _ = fw.Write([]byte("x"))
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/photos", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestPhotoHandler_Create_StoreError(t *testing.T) {
	store := &mockPhotoStore{
		createFn: func(_ context.Context, _ model.Photo) (*model.Photo, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	req := newMultipartRequest(t, http.MethodPost, "/photos", 10, 42, false, "err.jpg", []byte("x"))
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Create(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

// --- List ---

func TestPhotoHandler_List_OK(t *testing.T) {
	store := &mockPhotoStore{
		listFn: func(_ context.Context) ([]model.Photo, error) {
			return []model.Photo{samplePhoto}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/photos", nil)
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var photos []model.Photo
	if err := json.Unmarshal(rr.Body.Bytes(), &photos); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(photos) != 1 {
		t.Fatalf("expected 1 photo, got %d", len(photos))
	}
}

func TestPhotoHandler_List_Empty(t *testing.T) {
	store := &mockPhotoStore{
		listFn: func(_ context.Context) ([]model.Photo, error) {
			return nil, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/photos", nil)
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var photos []model.Photo
	if err := json.Unmarshal(rr.Body.Bytes(), &photos); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if photos == nil {
		t.Fatal("expected empty slice, got nil")
	}
}

func TestPhotoHandler_List_StoreError(t *testing.T) {
	store := &mockPhotoStore{
		listFn: func(_ context.Context) ([]model.Photo, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/photos", nil)
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).List(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

// --- GetByID ---

func TestPhotoHandler_GetByID_OK(t *testing.T) {
	store := &mockPhotoStore{
		getByIDFn: func(_ context.Context, id int64) (*model.Photo, error) {
			p := samplePhoto
			p.ID = id
			return &p, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/photos/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).GetByID(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestPhotoHandler_GetByID_NotFound(t *testing.T) {
	store := &mockPhotoStore{
		getByIDFn: func(_ context.Context, _ int64) (*model.Photo, error) {
			return nil, pgx.ErrNoRows
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/photos/99", nil)
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).GetByID(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestPhotoHandler_GetByID_InvalidID(t *testing.T) {
	store := &mockPhotoStore{}

	req := httptest.NewRequest(http.MethodGet, "/photos/abc", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).GetByID(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// --- ListByProduct ---

func TestPhotoHandler_ListByProduct_OK(t *testing.T) {
	store := &mockPhotoStore{
		listByProductIDFn: func(_ context.Context, productID int32) ([]model.Photo, error) {
			p := samplePhoto
			p.ProductID = productID
			return []model.Photo{p}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/10/photos", nil)
	req.SetPathValue("id", "10")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).ListByProduct(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var photos []model.Photo
	if err := json.Unmarshal(rr.Body.Bytes(), &photos); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(photos) != 1 {
		t.Fatalf("expected 1 photo, got %d", len(photos))
	}
}

func TestPhotoHandler_ListByProduct_InvalidID(t *testing.T) {
	store := &mockPhotoStore{}

	req := httptest.NewRequest(http.MethodGet, "/products/abc/photos", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).ListByProduct(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestPhotoHandler_ListByProduct_StoreError(t *testing.T) {
	store := &mockPhotoStore{
		listByProductIDFn: func(_ context.Context, _ int32) ([]model.Photo, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/10/photos", nil)
	req.SetPathValue("id", "10")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).ListByProduct(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

// --- Update ---

func TestPhotoHandler_Update_OK(t *testing.T) {
	store := &mockPhotoStore{
		updateFn: func(_ context.Context, p model.Photo) (*model.Photo, error) {
			return &p, nil
		},
	}

	req := newMultipartRequest(t, http.MethodPut, "/photos/1", 10, 42, false, "upd.jpg", []byte("updated"))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Update(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
}

func TestPhotoHandler_Update_NotFound(t *testing.T) {
	store := &mockPhotoStore{
		updateFn: func(_ context.Context, _ model.Photo) (*model.Photo, error) {
			return nil, pgx.ErrNoRows
		},
	}

	req := newMultipartRequest(t, http.MethodPut, "/photos/99", 10, 42, false, "upd.jpg", []byte("x"))
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Update(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestPhotoHandler_Update_InvalidID(t *testing.T) {
	store := &mockPhotoStore{}

	req := newMultipartRequest(t, http.MethodPut, "/photos/abc", 10, 42, false, "upd.jpg", []byte("x"))
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Update(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// --- Delete ---

func TestPhotoHandler_Delete_OK(t *testing.T) {
	store := &mockPhotoStore{
		deleteFn: func(_ context.Context, _ int64) error {
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/photos/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Delete(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d", http.StatusNoContent, rr.Code)
	}
}

func TestPhotoHandler_Delete_NotFound(t *testing.T) {
	store := &mockPhotoStore{
		deleteFn: func(_ context.Context, _ int64) error {
			return pgx.ErrNoRows
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/photos/99", nil)
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Delete(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestPhotoHandler_Delete_InvalidID(t *testing.T) {
	store := &mockPhotoStore{}

	req := httptest.NewRequest(http.MethodDelete, "/photos/abc", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	NewPhotoHandler(store, zap.NewNop()).Delete(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}
