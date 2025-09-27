package main

import (
	"api-lsp/db"
	"api-lsp/handlers"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	db.Init()

	r := gin.Default()
	r.POST("/create-produk", handlers.CreateProduk)
	r.PUT("/update-produk/:id", handlers.UpdateProduk)
	r.POST("/create-user", handlers.CreateUser)
	r.POST("/create-transaksi", handlers.CreateTransaksi)
	r.POST("/create-snap", handlers.GetSnap)
	r.POST("/login", handlers.Login)
	r.GET("/laporan", handlers.GetLaporan)
	r.GET("/produk", handlers.GetProduk)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
