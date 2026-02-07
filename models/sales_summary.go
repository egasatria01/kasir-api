package models

type ProdukTerlaris struct {
	Name    string `json:"name"`
	QtySold int    `json:"qty_sold"`
}

type SalesSummary struct {
	TotalRevenue   int            `json:"total_revenue"`
	TotalTransaksi int            `json:"total_transaksi"`
	ProdukTerlaris ProdukTerlaris `json:"produk_terlaris"`
}
