package handlers

import (
	"context"
	"net/http"

	"api-lsp/db"
	"api-lsp/models"

	"github.com/gin-gonic/gin"
)

func GetLaporan(c *gin.Context) {
	query := `
		SELECT u.username, p.nama_produk, t.total_barang,
		       (p.harga * t.total_barang) AS total_harga, 
		       p.kategori
		FROM laporan t
		JOIN users u ON u.id_user = t.id_user
		JOIN produk p ON p.id_produk = t.id_produk
	`

	rows, err := db.Pool.Query(context.Background(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal ambil laporan", "details": err.Error()})
		return
	}
	defer rows.Close()

	var laporan []models.Laporan

	for rows.Next() {
		var lr models.Laporan
		err := rows.Scan(&lr.Username, &lr.Produk, &lr.TotalBarang, &lr.TotalHarga, &lr.Kategori)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mapping laporan", "details": err.Error()})
			return
		}
		laporan = append(laporan, lr)
	}

	c.JSON(http.StatusOK, gin.H{
		"laporan": laporan,
	})
}
