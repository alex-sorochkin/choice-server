package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"choice/internal/model"
)

// CommentStore описывает CRUD-операции над комментариями, необходимые хендлеру.
type CommentStore interface {
	Create(ctx context.Context, c model.Comment) (*model.Comment, error)
	GetByID(ctx context.Context, id int64) (*model.Comment, error)
	List(ctx context.Context) ([]model.Comment, error)
	ListByProductID(ctx context.Context, productID int64) ([]model.Comment, error)
	Update(ctx context.Context, c model.Comment) (*model.Comment, error)
	Delete(ctx context.Context, id int64) error
}

// CommentHandler обрабатывает HTTP-запросы для ресурса comment.
type CommentHandler struct {
	store  CommentStore
	logger *zap.Logger
}

// NewCommentHandler создаёт новый CommentHandler с переданным хранилищем и логгером.
func NewCommentHandler(store CommentStore, logger *zap.Logger) *CommentHandler {
	return &CommentHandler{store: store, logger: logger}
}

// commentRequest описывает тело запроса при создании и обновлении комментария.
type commentRequest struct {
	UserID    int32  `json:"user_id"`
	ProductID int64  `json:"product_id"`
	Comment   string `json:"comment"`
}

// Create обрабатывает POST /comments — создаёт новый комментарий.
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req commentRequest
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

	c := model.Comment{
		UserID:    req.UserID,
		ProductID: req.ProductID,
		Comment:   req.Comment,
	}

	created, err := h.store.Create(r.Context(), c)
	if err != nil {
		err = fmt.Errorf("create comment: %w", err)
		h.logger.Error("failed to create comment",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// List обрабатывает GET /comments — возвращает список всех комментариев.
func (h *CommentHandler) List(w http.ResponseWriter, r *http.Request) {
	comments, err := h.store.List(r.Context())
	if err != nil {
		err = fmt.Errorf("list comments: %w", err)
		h.logger.Error("failed to list comments",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to list comments")
		return
	}

	if comments == nil {
		comments = []model.Comment{}
	}

	writeJSON(w, http.StatusOK, comments)
}

// GetByID обрабатывает GET /comments/{id} — возвращает комментарий по ID.
func (h *CommentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid comment id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	comment, err := h.store.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("get comment by id %d: %w", id, err)
			h.logger.Error("comment not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "comment not found")
			return
		}
		err = fmt.Errorf("get comment by id %d: %w", id, err)
		h.logger.Error("failed to get comment",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to get comment")
		return
	}

	writeJSON(w, http.StatusOK, comment)
}

// ListByProduct обрабатывает GET /products/{id}/comments — возвращает комментарии продукта.
func (h *CommentHandler) ListByProduct(w http.ResponseWriter, r *http.Request) {
	productID, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid product id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	comments, err := h.store.ListByProductID(r.Context(), productID)
	if err != nil {
		err = fmt.Errorf("list comments for product id %d: %w", productID, err)
		h.logger.Error("failed to list comments by product",
			zap.Error(err),
			zap.Int64("product_id", productID),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to list comments")
		return
	}

	if comments == nil {
		comments = []model.Comment{}
	}

	writeJSON(w, http.StatusOK, comments)
}

// Update обрабатывает PUT /comments/{id} — обновляет комментарий.
func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid comment id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req commentRequest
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

	c := model.Comment{
		ID:        id,
		UserID:    req.UserID,
		ProductID: req.ProductID,
		Comment:   req.Comment,
	}

	updated, err := h.store.Update(r.Context(), c)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("update comment id %d: %w", id, err)
			h.logger.Error("comment not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "comment not found")
			return
		}
		err = fmt.Errorf("update comment id %d: %w", id, err)
		h.logger.Error("failed to update comment",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to update comment")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

// Delete обрабатывает DELETE /comments/{id} — удаляет комментарий.
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid comment id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("delete comment id %d: %w", id, err)
			h.logger.Error("comment not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "comment not found")
			return
		}
		err = fmt.Errorf("delete comment id %d: %w", id, err)
		h.logger.Error("failed to delete comment",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to delete comment")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
