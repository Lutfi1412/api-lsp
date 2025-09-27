package handlers

import (
	"context"
	"net/http"
	"os"

	"api-lsp/db"
	"api-lsp/models"

	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	midtrans "github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

func GetSnap(c *gin.Context) {
	var input models.GetSnap
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	var harga int64
	queryHarga := `SELECT harga FROM produk WHERE id_produk = $1`
	err := db.Pool.QueryRow(context.Background(), queryHarga, input.IDProduk).Scan(&harga)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	// 2️⃣ Hitung total harga
	grossAmount := harga * int64(input.TotalBarang)
	s := snap.Client{}
	s.New(os.Getenv("MIDTRANS_SERVER_KEY"), midtrans.Sandbox)

	orderID := fmt.Sprintf("TRX-%d-%d", input.IDProduk, time.Now().Unix())

	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: grossAmount,
		},
	}

	snapResp, midErr := s.CreateTransaction(req)
	if midErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat transaksi Midtrans", "details": midErr.GetMessage()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Transaksi berhasil dibuat",
		"id_transaksi": input.IDProduk,
		"gross_amount": grossAmount,
		"snap_token":   snapResp.Token,
		"redirect_url": snapResp.RedirectURL,
	})
}
