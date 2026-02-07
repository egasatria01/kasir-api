package services

import (
	"kasir-api/models"
	"kasir-api/repositories"
)

type TransactionService struct {
	repo *repositories.TransactionRepository
}

func NewTransactionService(repo *repositories.TransactionRepository) *TransactionService {
	return &TransactionService{repo: repo}
}

func (s *TransactionService) Checkout(items []models.CheckoutItem) (*models.Transaction, error) {
	return s.repo.CreateTransaction(items)
}

func (s *TransactionService) GetSalesSummaryToday() (*models.SalesSummary, error) {
	totalRevenue, totalTransaksi, namaProduk, qtySold, err :=
		s.repo.GetSalesSummaryToday()

	if err != nil {
		return nil, err
	}

	result := &models.SalesSummary{
		TotalRevenue:   totalRevenue,
		TotalTransaksi: totalTransaksi,
		ProdukTerlaris: models.ProdukTerlaris{
			Name:    namaProduk,
			QtySold: qtySold,
		},
	}

	return result, nil
}
