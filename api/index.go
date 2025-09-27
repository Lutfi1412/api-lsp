package handler

import (
	"api-lsp/db"
	"api-lsp/handlers"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Global router instance untuk menghindari reinisialisasi
var router *gin.Engine

func init() {
	// Initialize database
	db.Init()

	// Set Gin ke production mode untuk Vercel
	gin.SetMode(gin.ReleaseMode)

	// Create router
	router = gin.New()

	// Middleware
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// CORS middleware (jika diperlukan)
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Routes - sama seperti di main.go Anda
	router.POST("/api/create-produk", handlers.CreateProduk)
	router.PUT("/api/update-produk/:id", handlers.UpdateProduk)
	router.POST("/api/create-user", handlers.CreateUser)
	router.POST("/api/create-transaksi", handlers.CreateTransaksi)
	router.POST("/api/create-snap", handlers.GetSnap)
	router.POST("/api/login", handlers.Login)
	router.GET("/api/laporan", handlers.GetLaporan)
	router.GET("/api/produk", handlers.GetProduk)

	// Health check endpoint
	router.GET("/api", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API Sport is running on Vercel!",
			"status":  "OK",
		})
	})

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to API Sport",
			"endpoints": []string{
				"/api/create-produk",
				"/api/update-produk/:id",
				"/api/create-user",
				"/api/create-transaksi",
				"/api/create-snap",
				"/api/login",
				"/api/laporan",
				"/api/produk",
			},
		})
	})
}

// Handler adalah entry point untuk Vercel
func Handler(w http.ResponseWriter, r *http.Request) {
	router.ServeHTTP(w, r)
}
