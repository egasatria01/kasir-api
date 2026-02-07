package main

import (
	"encoding/json"
	"fmt"
	"kasir-api/database"
	"kasir-api/handlers"
	"kasir-api/repositories"
	"kasir-api/services"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// var produk = []models.Product{
// 	{ID: 1, Nama: "INDOMIE GORENG", Harga: 3500, Stok: 10},
// 	{ID: 2, Nama: "Susu Ultra", Harga: 5000, Stok: 30},
// 	{ID: 3, Nama: "kecap", Harga: 2500, Stok: 20},
// }

// func getProdukByID(w http.ResponseWriter, r *http.Request) {
// 	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		http.Error(w, "invalid produk ID", http.StatusBadRequest)
// 		return
// 	}

// 	for _, p := range produk {
// 		if p.ID == id {
// 			w.Header().Set("Content-Type", "application/json")
// 			json.NewEncoder(w).Encode(p)
// 			return
// 		}
// 	}

// 	http.Error(w, "Produk belum ada", http.StatusNotFound)
// }

// // PUT localhost:8080/api/produk/{id}
// // function update produk
// func updateProduk(w http.ResponseWriter, r *http.Request) {
// 	//get id dari request
// 	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
// 	// ganti jadi
// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		http.Error(w, "invalid produk ID", http.StatusBadRequest)
// 		return
// 	}
// 	// get data dari request
// 	var updateProduk Produk
// 	err = json.NewDecoder(r.Body).Decode(&updateProduk)
// 	if err != nil {
// 		http.Error(w, "invalid produk ID", http.StatusBadRequest)
// 		return
// 	}
// 	// loop produk, cari id, ganti semua data dari request
// 	for i := range produk {
// 		if produk[i].ID == id {
// 			updateProduk.ID = id
// 			produk[i] = updateProduk
// 			w.Header().Set("Content-Type", "application/json")
// 			json.NewEncoder(w).Encode(updateProduk)
// 			return
// 		}
// 	}
// 	// http.Error(w, "Produk belum ada", http.StatusNotFound)
// }

// // DELETE localhost:8080/api/produk/{id}
// func deleteProduk(w http.ResponseWriter, r *http.Request) {
// 	// get id
// 	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
// 	// ganti id int
// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		http.Error(w, "invalid produk ID", http.StatusBadRequest)
// 		return
// 	}
// 	// loop produk cari ID, dapet index yang mau dihapus
// 	for i, p := range produk {
// 		if p.ID == id {
// 			//bikin slice baru dengan data sebelum dan sesudah index
// 			produk = append(produk[:i], produk[i+1:]...)
// 			w.Header().Set("Content-Type", "application/json")
// 			json.NewEncoder(w).Encode(map[string]string{
// 				"message": "sukses delete",
// 			})
// 			return
// 		}
// 	}
// 	http.Error(w, "invalid produk ID", http.StatusBadRequest)
// }

type Config struct {
	Port   string `mapstructure:"PORT"`
	DBConn string `mapstructure:"DB_CONN"`
}

func main() {

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if _, err := os.Stat(".env"); err == nil {
		viper.SetConfigFile(".env")
		_ = viper.ReadInConfig()
	}

	config := Config{
		Port:   viper.GetString("PORT"),
		DBConn: viper.GetString("DB_CONN"),
	}

	//setup database
	db, err := database.InitDB(config.DBConn)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	productRepo := repositories.NewProductRepository(db)
	productService := services.NewProductService(productRepo)
	productHandler := handlers.NewProductHandler(productService)

	transactionRepo := repositories.NewTransactionRepository(db)
	transactionService := services.NewTransactionService(transactionRepo)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	//setup routes
	http.HandleFunc("/api/produk", productHandler.HandleProduct)
	http.HandleFunc("/api/produk/", productHandler.HandleProductByID)
	http.HandleFunc("/api/checkout", transactionHandler.Checkout)
	http.HandleFunc(
		"/api/report/hari-ini",
		transactionHandler.GetSalesSummaryToday)

	//localhost:8080/health
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "OK",
			"message": "API Running",
		})
	})
	if config.Port == "" {
		config.Port = "8080"
	}

	addr := "0.0.0.0:" + config.Port
	fmt.Println("Server running di", addr)

	err = http.ListenAndServe(addr, nil)
	if err != nil {
		log.Fatal("gagal running server:", err)
	}
}
