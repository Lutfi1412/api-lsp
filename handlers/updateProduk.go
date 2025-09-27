package handlers

import (
	"context"
	"net/http"
	"strconv"

	"api-lsp/db"
	"api-lsp/models"

	"github.com/gin-gonic/gin"
)

func UpdateProduk(c *gin.Context) {
	// ambil id dari param
	id := c.Param("id")
	produkID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID harus angka"})
		return
	}

	// bind input
	var input models.CreateProduk
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	// query update
	query := `
		UPDATE produk
		SET nama_produk = $1, stok = $2, kategori = $3, harga = $4, gambar = $5
		WHERE id_produk = $6
	`
	_, err = db.Pool.Exec(context.Background(), query, input.NamaProduk, input.Stok, input.Kategori, input.Harga, input.Gambar, produkID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal update produk", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk updated successfully",
	})
}
