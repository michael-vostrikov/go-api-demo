package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"go-demo/internal/domain"
)

type ReviewRepository struct {
	db *DB
}

func NewReviewRepository(db *DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) GetForUpdate(ctx context.Context, id int) (domain.Review, error) {
	const query = `
		select id, user_id, product_id, status, field_values, created_at, processed_at
		from review
		where id = $1
		for update`

	var review domain.Review

	err := r.db.conn(ctx).
		QueryRow(ctx, query, id).
		Scan(
			&review.ID, &review.UserID, &review.ProductID, &review.Status,
			&review.FieldValues, &review.CreatedAt, &review.ProcessedAt,
		)
	if err != nil {
		return domain.Review{}, wrapErr("get review", err)
	}

	return review, nil
}

func (r *ReviewRepository) ListIDsByStatus(ctx context.Context, status domain.ReviewStatus, limit int) ([]int, error) {
	rows, err := r.db.conn(ctx).Query(ctx, `select id from review where status = $1 order by id limit $2`, status, limit)
	if err != nil {
		return nil, wrapErr("list reviews", err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return nil, wrapErr("list reviews", err)
	}

	return ids, nil
}

func (r *ReviewRepository) Create(ctx context.Context, review domain.Review) (domain.Review, error) {
	const query = `
		insert into review (user_id, product_id, status, field_values)
		values ($1, $2, $3, $4)
		returning id, created_at`

	err := r.db.conn(ctx).
		QueryRow(ctx, query, review.UserID, review.ProductID, review.Status, review.FieldValues).
		Scan(&review.ID, &review.CreatedAt)
	if err != nil {
		return domain.Review{}, wrapErr("create review", err)
	}

	return review, nil
}

func (r *ReviewRepository) UpdateStatus(ctx context.Context, review domain.Review) error {
	const query = `update review set status = $2, processed_at = $3 where id = $1`

	if _, err := r.db.conn(ctx).Exec(ctx, query, review.ID, review.Status, review.ProcessedAt); err != nil {
		return wrapErr("update review status", err)
	}

	return nil
}
