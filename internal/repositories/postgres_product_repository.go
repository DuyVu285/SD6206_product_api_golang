package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"

	"github.com/DuyVu285/SD6206_product_api_golang/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresProductRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresProductRepository(pool *pgxpool.Pool) *PostgresProductRepository {
	return &PostgresProductRepository{pool: pool}
}

const productColumns = `id, name, description, price::text, quantity, created_at, updated_at`

func scanProduct(row pgx.Row) (models.Product, error) {
	var product models.Product
	var price string
	err := row.Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&price,
		&product.Quantity,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Product{}, ErrProductNotFound
	}
	product.Price = json.Number(price)
	return product, err
}

func (r *PostgresProductRepository) Create(ctx context.Context, input models.ProductValues) (models.Product, error) {
	query := `INSERT INTO products (name, description, price, quantity)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + productColumns
	price := pgtype.Numeric{Int: big.NewInt(input.PriceCents), Exp: -2, Valid: true}
	return scanProduct(r.pool.QueryRow(ctx, query, input.Name, input.Description, price, input.Quantity))
}

func (r *PostgresProductRepository) List(ctx context.Context, keyword string) ([]models.Product, error) {
	query := `SELECT ` + productColumns + ` FROM products
		WHERE ($1 = '' OR name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')
		ORDER BY id`
	rows, err := r.pool.Query(ctx, query, keyword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func (r *PostgresProductRepository) GetByID(ctx context.Context, id int64) (models.Product, error) {
	query := `SELECT ` + productColumns + ` FROM products WHERE id = $1`
	return scanProduct(r.pool.QueryRow(ctx, query, id))
}

func (r *PostgresProductRepository) Update(ctx context.Context, id int64, input models.ProductValues) (models.Product, error) {
	query := `UPDATE products
		SET name = $2, description = $3, price = $4, quantity = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + productColumns
	price := pgtype.Numeric{Int: big.NewInt(input.PriceCents), Exp: -2, Valid: true}
	return scanProduct(r.pool.QueryRow(ctx, query, id, input.Name, input.Description, price, input.Quantity))
}

func (r *PostgresProductRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}
