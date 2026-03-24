package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"choice/internal/model"
)

// ProductRepository предоставляет CRUD-операции над таблицей products.
type ProductRepository struct {
	pool *pgxpool.Pool
}

// NewProductRepository создаёт новый экземпляр ProductRepository.
func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

// Create сохраняет новый продукт в БД и возвращает его с заполненным ID.
func (r *ProductRepository) Create(ctx context.Context, p model.Product) (*model.Product, error) {
	const q = `
		INSERT INTO products (code, name, rate, last_sync_at, is_moderated)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (code) 
		DO UPDATE SET last_sync_at = Now()
		RETURNING id, code, name, rate, last_sync_at, is_moderated`

	row := r.pool.QueryRow(ctx, q,
		p.Code, p.Name, p.Rate, time.Now(), p.IsModerated,
	)

	result, err := scanProduct(row)
	if err != nil {
		return nil, fmt.Errorf("product repository: create: %w", err)
	}

	return result, nil
}

// GetByID возвращает продукт по его идентификатору.
// Возвращает pgx.ErrNoRows, если продукт не найден.
func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	const q = `
		SELECT id, code, name, rate, last_sync_at, is_moderated
		FROM products
		WHERE id = $1`

	row := r.pool.QueryRow(ctx, q, id)

	result, err := scanProduct(row)
	if err != nil {
		return nil, fmt.Errorf("product repository: get by id: %w", err)
	}

	return result, nil
}

// List возвращает список всех продуктов, отсортированных по id.
func (r *ProductRepository) List(ctx context.Context) ([]model.Product, error) {
	const q = `
		SELECT id, code, name, rate, last_sync_at, is_moderated
		FROM products
		ORDER BY id`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("product repository: list: %w", err)
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("product repository: list scan: %w", err)
		}
		products = append(products, *p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("product repository: list rows: %w", err)
	}

	return products, nil
}

// Update обновляет данные продукта и возвращает обновлённую запись.
// Возвращает pgx.ErrNoRows, если продукт с таким ID не существует.
func (r *ProductRepository) Update(ctx context.Context, p model.Product) (*model.Product, error) {
	const q = `
		UPDATE products
		SET code = $1, name = $2, rate = $3, last_sync_at = $4, is_moderated = $5
		WHERE id = $6
		RETURNING id, code, name, rate, last_sync_at, is_moderated`

	row := r.pool.QueryRow(ctx, q,
		p.Code, p.Name, p.Rate, p.LastSyncAt, p.IsModerated, p.ID,
	)

	result, err := scanProduct(row)
	if err != nil {
		return nil, fmt.Errorf("product repository: update: %w", err)
	}

	return result, nil
}

// Delete удаляет продукт по идентификатору.
func (r *ProductRepository) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM products WHERE id = $1`

	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("product repository: delete: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("product repository: delete: %w", pgx.ErrNoRows)
	}

	return nil
}

// scanner объединяет pgx.Row и pgx.Rows для единого метода сканирования.
type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(s scanner) (*model.Product, error) {
	var p model.Product
	if err := s.Scan(
		&p.ID,
		&p.Code,
		&p.Name,
		&p.Rate,
		&p.LastSyncAt,
		&p.IsModerated,
	); err != nil {
		return nil, fmt.Errorf("product repository: scan: %w", err)
	}
	return &p, nil
}
