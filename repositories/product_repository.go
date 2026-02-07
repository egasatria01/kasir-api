package repositories

import (
	"database/sql"
	"errors"
	"kasir-api/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (repo *ProductRepository) GetAll(name string) ([]models.Product, error) {
	query := `SELECT p.id, p.name, p.price, p.stock, p.category_id, COALESCE(c.name, '') AS category_name
	FROM products p LEFT JOIN categories c ON p.category_id = c.id`

	var args []interface{}
	if name != "" {
		query += " WHERE p.name ILIKE $1"
		args = append(args, "%"+name+"%")
	}
	rows, err := repo.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.CategoryID,
			&p.CategoryName,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

// --- POST /api/produk ---
func (repo *ProductRepository) Create(product *models.Product) error {
	query := `
	INSERT INTO products (name, price, stock, category_id)
	VALUES ($1, $2, $3, $4)
	RETURNING id
	`

	return repo.db.QueryRow(
		query,
		product.Name,
		product.Price,
		product.Stock,
		product.CategoryID,
	).Scan(&product.ID)
}

// --- GET /api/produk/{id} ---
func (repo *ProductRepository) GetByID(id int) (*models.Product, error) {
	query := `
	SELECT
		p.id,
		p.name,
		p.price,
		p.stock,
		p.category_id,
		COALESCE(c.name, '') AS category_name
	FROM products p
	LEFT JOIN categories c ON p.category_id = c.id
	WHERE p.id = $1
	`

	var p models.Product
	err := repo.db.QueryRow(query, id).Scan(
		&p.ID,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.CategoryID,
		&p.CategoryName,
	)
	if err != nil {
		return nil, errors.New("product tidak ditemukan")
	}
	return &p, nil
}

func (repo *ProductRepository) Update(product *models.Product) error {
	query := "UPDATE products SET name	= $1, price = $2, stock = $3 WHERE id = $4"
	result, err := repo.db.Exec(query, product.Name, product.Price, product.Stock, product.ID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("product tidak ditemukan")
	}
	return nil
}

func (repo *ProductRepository) Delete(id int) error {
	query := "DELETE FROM products WHERE id = $1"
	result, err := repo.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("product tidak ditemukan")
	}
	return err
}
