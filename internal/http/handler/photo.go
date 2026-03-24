package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"choice/internal/model"
)

// PhotoStore описывает CRUD-операции над фотографиями, необходимые хендлеру.
type PhotoStore interface {
	Create(ctx context.Context, p model.Photo) (*model.Photo, error)
	GetByID(ctx context.Context, id int64) (*model.Photo, error)
	List(ctx context.Context) ([]model.Photo, error)
	ListByProductID(ctx context.Context, productID int32) ([]model.Photo, error)
	Update(ctx context.Context, p model.Photo) (*model.Photo, error)
	Delete(ctx context.Context, id int64) error
}

// PhotoHandler обрабатывает HTTP-запросы для ресурса photo.
type PhotoHandler struct {
	store  PhotoStore
	logger *zap.Logger
}

// NewPhotoHandler создаёт новый PhotoHandler с переданным хранилищем и логгером.
func NewPhotoHandler(store PhotoStore, logger *zap.Logger) *PhotoHandler {
	return &PhotoHandler{store: store, logger: logger}
}

const maxPhotoSize = 32 << 20 // 32 MB

// parsePhotoForm читает multipart-форму и возвращает заполненную модель Photo.
// Поля формы: product_id (int32), user_id (int32), is_main (bool), file (binary).
func parsePhotoForm(r *http.Request) (model.Photo, error) {
	if err := r.ParseMultipartForm(maxPhotoSize); err != nil {
		return model.Photo{}, fmt.Errorf("parse multipart form: %w", err)
	}

	productID, err := strconv.ParseInt(r.FormValue("product_id"), 10, 32)
	if err != nil {
		return model.Photo{}, fmt.Errorf("parse product_id: %w", err)
	}

	userID, err := strconv.ParseInt(r.FormValue("user_id"), 10, 32)
	if err != nil {
		return model.Photo{}, fmt.Errorf("parse user_id: %w", err)
	}

	isMain, _ := strconv.ParseBool(r.FormValue("is_main"))

	file, header, err := r.FormFile("file")
	if err != nil {
		return model.Photo{}, fmt.Errorf("read form file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return model.Photo{}, fmt.Errorf("read file data: %w", err)
	}

	return model.Photo{
		ProductID: int32(productID),
		UserID:    int32(userID),
		FileName:  header.Filename,
		FileData:  data,
		IsMain:    isMain,
	}, nil
}

// Create обрабатывает POST /photos — загружает и сохраняет фотографию.
func (h *PhotoHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO remove
	h.logger.Info("start create photo")

	p, err := parsePhotoForm(r)
	if err != nil {
		err = fmt.Errorf("parse photo form: %w", err)
		h.logger.Error("invalid photo request",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.store.Create(r.Context(), p)
	if err != nil {
		err = fmt.Errorf("create photo: %w", err)
		h.logger.Error("failed to create photo",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to create photo")
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// List обрабатывает GET /photos — возвращает список всех фотографий.
func (h *PhotoHandler) List(w http.ResponseWriter, r *http.Request) {
	photos, err := h.store.List(r.Context())
	if err != nil {
		err = fmt.Errorf("list photos: %w", err)
		h.logger.Error("failed to list photos",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to list photos")
		return
	}

	if photos == nil {
		photos = []model.Photo{}
	}

	writeJSON(w, http.StatusOK, photos)
}

// GetByID обрабатывает GET /photos/{id} — возвращает фотографию по ID.
// Бинарное содержимое поля FileData кодируется в base64 стандартным JSON-маршалером.
func (h *PhotoHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid photo id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	photo, err := h.store.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("get photo by id %d: %w", id, err)
			h.logger.Error("photo not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "photo not found")
			return
		}
		err = fmt.Errorf("get photo by id %d: %w", id, err)
		h.logger.Error("failed to get photo",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to get photo")
		return
	}

	writeJSON(w, http.StatusOK, photo)
}

// ListByProduct обрабатывает GET /products/{id}/photos — возвращает фотографии продукта.
func (h *PhotoHandler) ListByProduct(w http.ResponseWriter, r *http.Request) {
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

	photos, err := h.store.ListByProductID(r.Context(), int32(productID))
	if err != nil {
		err = fmt.Errorf("list photos for product id %d: %w", productID, err)
		h.logger.Error("failed to list photos by product",
			zap.Error(err),
			zap.Int64("product_id", productID),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to list photos")
		return
	}

	if photos == nil {
		photos = []model.Photo{}
	}

	writeJSON(w, http.StatusOK, photos)
}

// Update обрабатывает PUT /photos/{id} — обновляет фотографию.
func (h *PhotoHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid photo id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	p, err := parsePhotoForm(r)
	if err != nil {
		err = fmt.Errorf("parse photo form: %w", err)
		h.logger.Error("invalid photo request",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	p.ID = id

	updated, err := h.store.Update(r.Context(), p)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("update photo id %d: %w", id, err)
			h.logger.Error("photo not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "photo not found")
			return
		}
		err = fmt.Errorf("update photo id %d: %w", id, err)
		h.logger.Error("failed to update photo",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to update photo")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

// Delete обрабатывает DELETE /photos/{id} — удаляет фотографию.
func (h *PhotoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.logger.Error("invalid photo id",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("delete photo id %d: %w", id, err)
			h.logger.Error("photo not found",
				zap.Error(err),
				zap.Int64("id", id),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			respondError(w, http.StatusNotFound, "photo not found")
			return
		}
		err = fmt.Errorf("delete photo id %d: %w", id, err)
		h.logger.Error("failed to delete photo",
			zap.Error(err),
			zap.Int64("id", id),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)
		respondError(w, http.StatusInternalServerError, "failed to delete photo")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
