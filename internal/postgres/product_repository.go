package postgres

import (
	"context"

	"go-demo/internal/domain"
)

const selectProduct = `
	select id, user_id, category_id, name, description, status, created_at
	from product
	where id = $1`

type ProductRepository struct {
	db *DB
}

func NewProductRepository(db *DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Get(ctx context.Context, id int) (domain.Product, error) {
	return r.get(ctx, selectProduct, id)
}

func (r *ProductRepository) GetForUpdate(ctx context.Context, id int) (domain.Product, error) {
	return r.get(ctx, selectProduct+` for update`, id)
}

func (r *ProductRepository) get(ctx context.Context, query string, id int) (domain.Product, error) {
	var p domain.Product

	err := r.db.conn(ctx).
		QueryRow(ctx, query, id).
		Scan(&p.ID, &p.UserID, &p.CategoryID, &p.Name, &p.Description, &p.Status, &p.CreatedAt)
	if err != nil {
		return domain.Product{}, wrapErr("get product", err)
	}

	return p, nil
}

func (r *ProductRepository) Create(ctx context.Context, p domain.Product) (domain.Product, error) {
	const query = `
		insert into product (user_id, category_id, name, description, status)
		values ($1, $2, $3, $4, $5)
		returning id, created_at`

	err := r.db.conn(ctx).
		QueryRow(ctx, query, p.UserID, p.CategoryID, p.Name, p.Description, p.Status).
		Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return domain.Product{}, wrapErr("create product", err)
	}

	return p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p domain.Product) error {
	const query = `
		update product
		set category_id = $2, name = $3, description = $4, status = $5
		where id = $1`

	if _, err := r.db.conn(ctx).Exec(ctx, query, p.ID, p.CategoryID, p.Name, p.Description, p.Status); err != nil {
		return wrapErr("update product", err)
	}

	return nil
}

func (r *ProductRepository) CategoryExists(ctx context.Context, id int) (bool, error) {
	var exists bool

	err := r.db.conn(ctx).
		QueryRow(ctx, `select exists(select 1 from category where id = $1)`, id).
		Scan(&exists)
	if err != nil {
		return false, wrapErr("check category", err)
	}

	return exists, nil
}

func (r *ProductRepository) GetChange(ctx context.Context, productID int) (domain.ProductChange, error) {
	change := domain.ProductChange{ProductID: productID}

	err := r.db.conn(ctx).
		QueryRow(ctx, `select field_values from product_change where product_id = $1`, productID).
		Scan(&change.FieldValues)
	if err != nil {
		return domain.ProductChange{}, wrapErr("get product change", err)
	}

	return change, nil
}

func (r *ProductRepository) SaveChange(ctx context.Context, change domain.ProductChange) error {
	const query = `
		insert into product_change (product_id, field_values)
		values ($1, $2)
		on conflict (product_id) do update set field_values = excluded.field_values`

	if _, err := r.db.conn(ctx).Exec(ctx, query, change.ProductID, change.FieldValues); err != nil {
		return wrapErr("save product change", err)
	}

	return nil
}

func (r *ProductRepository) DeleteChange(ctx context.Context, productID int) error {
	if _, err := r.db.conn(ctx).Exec(ctx, `delete from product_change where product_id = $1`, productID); err != nil {
		return wrapErr("delete product change", err)
	}

	return nil
}
