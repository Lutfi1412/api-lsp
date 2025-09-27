package handlers

import (
	"context"
	"net/http"

	"api-lsp/db"
	"api-lsp/models"

	"github.com/gin-gonic/gin"
)

func CreateTransaksi(c *gin.Context) {
	var input models.CreateTransaksi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}
	query := `
		INSERT INTO laporan (id_user, id_produk, metode_pembayaran, total_barang)
		VALUES ($1, $2, $3, $4)
	`
	_, err := db.Pool.Exec(context.Background(), query,
		input.IDUser,
		input.IDProduk,
		input.MetodePembayaran,
		input.TotalBarang,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal insert transaksi", "details": err.Error()})
		return
	}

	// 5️⃣ Response ke client
	c.JSON(http.StatusOK, gin.H{
		"message": "Transaksi berhasil dibuat",
	})
}
