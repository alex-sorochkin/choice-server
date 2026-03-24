package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"choice/internal/model"
)

// PhotoRepository предоставляет CRUD-операции над таблицей photos.
type PhotoRepository struct {
	pool *pgxpool.Pool
}

// NewPhotoRepository создаёт новый экземпляр PhotoRepository.
func NewPhotoRepository(pool *pgxpool.Pool) *PhotoRepository {
	return &PhotoRepository{pool: pool}
}

// Create сохраняет новую фотографию в БД и возвращает её с заполненным ID.
func (r *PhotoRepository) Create(ctx context.Context, p model.Photo) (*model.Photo, error) {
	const q = `
		INSERT INTO photos (product_id, user_id, file_name, file_data, is_main)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, product_id, user_id, file_name, file_data, is_main`

	row := r.pool.QueryRow(ctx, q, p.ProductID, p.UserID, p.FileName, p.FileData, p.IsMain)

	result, err := scanPhoto(row)
	if err != nil {
		return nil, fmt.Errorf("photo repository: create: %w", err)
	}

	return result, nil
}

// GetByID возвращает фотографию по её идентификатору.
// Возвращает pgx.ErrNoRows, если фотография не найдена.
func (r *PhotoRepository) GetByID(ctx context.Context, id int64) (*model.Photo, error) {
	const q = `
		SELECT id, product_id, user_id, file_name, file_data, is_main
		FROM photos
		WHERE id = $1`

	row := r.pool.QueryRow(ctx, q, id)

	result, err := scanPhoto(row)
	if err != nil {
		return nil, fmt.Errorf("photo repository: get by id: %w", err)
	}

	return result, nil
}

// List возвращает список всех фотографий, отсортированных по id.
func (r *PhotoRepository) List(ctx context.Context) ([]model.Photo, error) {
	const q = `
		SELECT id, product_id, user_id, file_name, file_data, is_main
		FROM photos
		ORDER BY id`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("photo repository: list: %w", err)
	}
	defer rows.Close()

	return collectPhotos(rows, "list")
}

// ListByProductID возвращает все фотографии для указанного продукта.
func (r *PhotoRepository) ListByProductID(ctx context.Context, productID int32) ([]model.Photo, error) {
	const q = `
		SELECT id, product_id, user_id, file_name, file_data, is_main
		FROM photos
		WHERE product_id = $1
		ORDER BY id`

	rows, err := r.pool.Query(ctx, q, productID)
	if err != nil {
		return nil, fmt.Errorf("photo repository: list by product id: %w", err)
	}
	defer rows.Close()

	return collectPhotos(rows, "list by product id")
}

// Update обновляет данные фотографии и возвращает обновлённую запись.
// Возвращает pgx.ErrNoRows, если фотография с таким ID не существует.
func (r *PhotoRepository) Update(ctx context.Context, p model.Photo) (*model.Photo, error) {
	const q = `
		UPDATE photos
		SET product_id = $1, user_id = $2, file_name = $3, file_data = $4, is_main = $5
		WHERE id = $6
		RETURNING id, product_id, user_id, file_name, file_data, is_main`

	row := r.pool.QueryRow(ctx, q, p.ProductID, p.UserID, p.FileName, p.FileData, p.IsMain, p.ID)

	result, err := scanPhoto(row)
	if err != nil {
		return nil, fmt.Errorf("photo repository: update: %w", err)
	}

	return result, nil
}

// Delete удаляет фотографию по идентификатору.
func (r *PhotoRepository) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM photos WHERE id = $1`

	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("photo repository: delete: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("photo repository: delete: %w", pgx.ErrNoRows)
	}

	return nil
}

func collectPhotos(rows pgx.Rows, op string) ([]model.Photo, error) {
	var photos []model.Photo
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, fmt.Errorf("photo repository: %s scan: %w", op, err)
		}
		photos = append(photos, *p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("photo repository: %s rows: %w", op, err)
	}

	return photos, nil
}

func scanPhoto(s scanner) (*model.Photo, error) {
	var p model.Photo
	if err := s.Scan(&p.ID, &p.ProductID, &p.UserID, &p.FileName, &p.FileData, &p.IsMain); err != nil {
		return nil, err
	}
	return &p, nil
}
