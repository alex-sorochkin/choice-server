package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"choice/internal/model"
)

// CommentRepository предоставляет CRUD-операции над таблицей comments.
type CommentRepository struct {
	pool *pgxpool.Pool
}

// NewCommentRepository создаёт новый экземпляр CommentRepository.
func NewCommentRepository(pool *pgxpool.Pool) *CommentRepository {
	return &CommentRepository{pool: pool}
}

// Create сохраняет новый комментарий в БД и возвращает его с заполненным ID.
func (r *CommentRepository) Create(ctx context.Context, c model.Comment) (*model.Comment, error) {
	const q = `
		INSERT INTO comments (user_id, product_id, comment)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, product_id, comment`

	row := r.pool.QueryRow(ctx, q, c.UserID, c.ProductID, c.Comment)

	result, err := scanComment(row)
	if err != nil {
		return nil, fmt.Errorf("comment repository: create: %w", err)
	}

	return result, nil
}

// GetByID возвращает комментарий по его идентификатору.
// Возвращает pgx.ErrNoRows, если комментарий не найден.
func (r *CommentRepository) GetByID(ctx context.Context, id int64) (*model.Comment, error) {
	const q = `
		SELECT id, user_id, product_id, comment
		FROM comments
		WHERE id = $1`

	row := r.pool.QueryRow(ctx, q, id)

	result, err := scanComment(row)
	if err != nil {
		return nil, fmt.Errorf("comment repository: get by id: %w", err)
	}

	return result, nil
}

// List возвращает список всех комментариев, отсортированных по id.
func (r *CommentRepository) List(ctx context.Context) ([]model.Comment, error) {
	const q = `
		SELECT id, user_id, product_id, comment
		FROM comments
		ORDER BY id`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("comment repository: list: %w", err)
	}
	defer rows.Close()

	return collectComments(rows, "list")
}

// ListByProductID возвращает все комментарии для указанного продукта.
func (r *CommentRepository) ListByProductID(ctx context.Context, productID int64) ([]model.Comment, error) {
	const q = `
		SELECT id, user_id, product_id, comment
		FROM comments
		WHERE product_id = $1
		ORDER BY id`

	rows, err := r.pool.Query(ctx, q, productID)
	if err != nil {
		return nil, fmt.Errorf("comment repository: list by product id: %w", err)
	}
	defer rows.Close()

	return collectComments(rows, "list by product id")
}

// Update обновляет данные комментария и возвращает обновлённую запись.
// Возвращает pgx.ErrNoRows, если комментарий с таким ID не существует.
func (r *CommentRepository) Update(ctx context.Context, c model.Comment) (*model.Comment, error) {
	const q = `
		UPDATE comments
		SET user_id = $1, product_id = $2, comment = $3
		WHERE id = $4
		RETURNING id, user_id, product_id, comment`

	row := r.pool.QueryRow(ctx, q, c.UserID, c.ProductID, c.Comment, c.ID)

	result, err := scanComment(row)
	if err != nil {
		return nil, fmt.Errorf("comment repository: update: %w", err)
	}

	return result, nil
}

// Delete удаляет комментарий по идентификатору.
func (r *CommentRepository) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM comments WHERE id = $1`

	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("comment repository: delete: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("comment repository: delete: %w", pgx.ErrNoRows)
	}

	return nil
}

func collectComments(rows pgx.Rows, op string) ([]model.Comment, error) {
	var comments []model.Comment
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, fmt.Errorf("comment repository: %s scan: %w", op, err)
		}
		comments = append(comments, *c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("comment repository: %s rows: %w", op, err)
	}

	return comments, nil
}

func scanComment(s scanner) (*model.Comment, error) {
	var c model.Comment
	if err := s.Scan(&c.ID, &c.UserID, &c.ProductID, &c.Comment); err != nil {
		return nil, err
	}
	return &c, nil
}
