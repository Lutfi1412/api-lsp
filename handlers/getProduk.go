package handlers

import (
	"context"
	"net/http"

	"api-lsp/db"
	"api-lsp/models"

	"github.com/gin-gonic/gin"
)

func GetProduk(c *gin.Context) {
	query := `SELECT id_produk, nama_produk, kategori, harga, stok, gambar FROM produk`

	rows, err := db.Pool.Query(context.Background(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal ambil produk", "details": err.Error()})
		return
	}
	defer rows.Close()

	// Map kategori -> list produk
	produkByKategori := make(map[string][]models.Produk)

	for rows.Next() {
		var p models.Produk
		err := rows.Scan(&p.IDProduk, &p.NamaProduk, &p.Kategori, &p.Harga, &p.Stok, &p.Gambar)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mapping produk", "details": err.Error()})
			return
		}

		produkByKategori[p.Kategori] = append(produkByKategori[p.Kategori], p)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "sukses",
		"data":   produkByKategori,
	})
}
