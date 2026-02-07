package models

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Product struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Price        int    `json:"price"`
	Stock        int    `json:"stock"`
	CategoryID   int    `json:"category_id"`
	CategoryName string `json:"category_name"`
}

// type CheckoutRequest struct {
// 	Items []CheckoutItem `json:"items"`

// }

// type CheckoutItem struct {
// 	ProductID int `json:"product_id"`
// 	Quantity  int `json:"quantity"`
// }
