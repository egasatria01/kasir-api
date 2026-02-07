package repositories

import (
	"database/sql"
	"fmt"
	"kasir-api/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (repo *TransactionRepository) CreateTransaction(items []models.CheckoutItem) (*models.Transaction, error) {
	var (
		res *models.Transaction
	)

	tx, err := repo.db.Begin()
	if err != nil {
		return nil, err
	}

	defer tx.Rollback()
	// inisialisasi subtotal ->jumlahh total transaksi keseluruhan
	totalAmount := 0
	// inisialisasi models transactionDetails -> nanti kita insert ke db
	details := make([]models.TransactionDetails, 0)
	// loop setiap item
	for _, item := range items {
		var productname string
		var productID, price, stock int
		// get product dapat pricing
		err := tx.QueryRow("SELECT id, name, price, stock FROM products where id = $1", item.ProductID).Scan(&productID, &productname, &price, &stock)
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("produk id tidak ada %d", item.ProductID)
		}

		if err != nil {
			return nil, err
		}
		defer tx.Rollback()

		// ditambah ke dalam subtotal
		// hitung current total = quantity * pricing
		subtotal := item.Quantity * price
		totalAmount += subtotal

		// kurangi jumlah stok
		_, err = tx.Exec("UPDATE products SET stock = stock - $1 WHERE id = $2", item.Quantity, item.ProductID)
		if err != nil {
			return nil, err
		}

		// item dimasukkin ke transactionDetails
		details = append(details, models.TransactionDetails{
			ProductID:   productID,
			ProductName: productname,
			Quantity:    item.Quantity,
			Subtotal:    subtotal,
		})
	}

	//insert transaction
	var transactionID int
	err = tx.QueryRow("INSERT INTO transactions (total_amount) VALUES ($1) RETURNING id", totalAmount).Scan(&transactionID)
	if err != nil {
		return nil, err
	}
	// insert transaction details

	for i, detail := range details {
		details[i].TransactionID = transactionID
		_, err := tx.Exec("INSERT INTO transaction_details (transaction_id, product_id, quantity, subtotal) VALUES ($1, $2, $3, $4)",
			transactionID, detail.ProductID, detail.Quantity, detail.Subtotal)
		if err != nil {
			return nil, err
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	res = &models.Transaction{
		ID:          transactionID,
		TotalAmount: totalAmount,
		Details:     details,
	}
	return res, nil
}

func (repo *TransactionRepository) GetSalesSummaryToday() (int, int, string, int, error) {
	var (
		totalRevenue   int
		totalTransaksi int
		namaProduk     string
		qtySold        int
	)

	// total revenue hari ini
	err := repo.db.QueryRow(`
		SELECT COALESCE(SUM(total_amount), 0)
		FROM transactions
		WHERE DATE(created_at) = CURRENT_DATE
	`).Scan(&totalRevenue)
	if err != nil {
		return 0, 0, "", 0, err
	}

	// total transaksi hari ini
	err = repo.db.QueryRow(`
		SELECT COUNT(*)
		FROM transactions
		WHERE DATE(created_at) = CURRENT_DATE
	`).Scan(&totalTransaksi)
	if err != nil {
		return 0, 0, "", 0, err
	}

	// produk terlaris hari ini
	err = repo.db.QueryRow(`
		SELECT p.name, SUM(td.quantity) AS total_qty
		FROM transaction_details td
		JOIN transactions t ON td.transaction_id = t.id
		JOIN products p ON td.product_id = p.id
		WHERE DATE(t.created_at) = CURRENT_DATE
		GROUP BY p.name
		ORDER BY total_qty DESC
		LIMIT 1
	`).Scan(&namaProduk, &qtySold)

	// kalau belum ada transaksi hari ini
	if err == sql.ErrNoRows {
		return totalRevenue, totalTransaksi, "", 0, nil
	}

	if err != nil {
		return 0, 0, "", 0, err
	}

	return totalRevenue, totalTransaksi, namaProduk, qtySold, nil
}
