package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	productpb "choice/generated/productpb"
	"choice/internal/model"
)

// ProductStore описывает CRUD-операции над продуктами, необходимые хендлеру.
type ProductStore interface {
	Create(ctx context.Context, p model.Product) (*model.Product, error)
	GetByID(ctx context.Context, id int64) (*model.Product, error)
	List(ctx context.Context) ([]model.Product, error)
	Update(ctx context.Context, p model.Product) (*model.Product, error)
	Delete(ctx context.Context, id int64) error
}

// ProductHandler обрабатывает HTTP-запросы для ресурса product.
type ProductHandler struct {
	store  ProductStore
	logger *zap.Logger
}

// NewProductHandler создаёт новый ProductHandler с переданным хранилищем и логгером.
func NewProductHandler(store ProductStore, logger *zap.Logger) *ProductHandler {
	return &ProductHandler{store: store, logger: logger}
}

// productRequest описывает тело запроса при создании и обновлении продукта.
type productRequest struct {
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Rate        float64    `json:"rate"`
	Comment     *string    `json:"comment"`
	LastSyncAt  *time.Time `json:"last_sync_at"`
	IsModerated bool       `json:"is_moderated"`
}

// Create обрабатывает POST /products — создаёт новый продукт.
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req productpb.ProductCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		err = fmt.Errorf("decode request body: %w", err)
		h.logger.Error("invalid request body",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p := model.Product{
		Code:        req.Code,
		Name:        req.Name,
		Rate:        float64(req.Rate),
		IsModerated: req.IsModerated,
	}

	created, err := h.store.Create(r.Context(), p)
	if err != nil {
		err = fmt.Errorf("create product: %w", err)
		h.logger.Error("failed to create product",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to create product")
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// List обрабатывает GET /products — возвращает список всех продуктов.
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("start list products")

	products, err := h.store.List(r.Context())
	if err != nil {
		err = fmt.Errorf("list products: %w", err)
		h.logger.Error("failed to list products",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	if products == nil {
		products = []model.Product{}
	}

	// TODO remove
	h.logger.Info("products dump", zap.Any("products", products))

	writeJSON(w, http.StatusOK, products)
}

// GetByID обрабатывает GET /products/{id} — возвращает продукт по ID.
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid product id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	product, err := h.store.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("get product by id %d: %w", id, err)
			h.logger.Error("product not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		err = fmt.Errorf("get product by id %d: %w", id, err)
		h.logger.Error("failed to get product",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to get product")
		return
	}

	writeJSON(w, http.StatusOK, product)
}

// Update обрабатывает PUT /products/{id} — обновляет продукт.
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid product id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req productRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		err = fmt.Errorf("decode request body: %w", err)
		h.logger.Error("invalid request body",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p := model.Product{
		ID:          id,
		Code:        req.Code,
		Name:        req.Name,
		Rate:        req.Rate,
		LastSyncAt:  req.LastSyncAt,
		IsModerated: req.IsModerated,
	}

	updated, err := h.store.Update(r.Context(), p)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("update product id %d: %w", id, err)
			h.logger.Error("product not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		err = fmt.Errorf("update product id %d: %w", id, err)
		h.logger.Error("failed to update product",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to update product")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

// Delete обрабатывает DELETE /products/{id} — удаляет продукт.
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid product id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("delete product id %d: %w", id, err)
			h.logger.Error("product not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		err = fmt.Errorf("delete product id %d: %w", id, err)
		h.logger.Error("failed to delete product",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to delete product")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
