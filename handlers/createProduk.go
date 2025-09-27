package handlers

import (
	"context"
	"net/http"

	"api-lsp/db"
	"api-lsp/models"

	"github.com/gin-gonic/gin"
)

func CreateProduk(c *gin.Context) {
	var input models.CreateProduk
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	query := `
		INSERT INTO produk (nama_produk, kategori, harga, stok, gambar)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := db.Pool.Exec(
		context.Background(),
		query,
		input.NamaProduk,
		input.Kategori,
		input.Harga,
		input.Stok,
		input.Gambar,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal insert produk", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk created successfully",
		"data":    input,
	})
}
