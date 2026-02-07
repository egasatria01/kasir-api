package models

// import "kasir-api/repositories"

// import "kasir-api/repositories"

type Transaction struct {
	ID          int                  `json:"id"`
	TotalAmount int                  `json:"total_amount"`
	Details     []TransactionDetails `json:"transaction_details"`
}

type TransactionDetails struct {
	ID            int    `json:"id"`
	TransactionID int    `json:"transaction_id"`
	ProductID     int    `json:"product_id"`
	ProductName   string `json:"product_name"`
	Quantity      int    `json:"quantity"`
	Subtotal      int    `json:"subtotal"`
}

type CheckoutRequest struct {
	Items []CheckoutItem `json:"items"`
}

type CheckoutItem struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

// type TransactionService struct {
// 	transactionRepo *repositories.TransactionRepository
// }
