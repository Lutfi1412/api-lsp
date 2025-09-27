package handlers

import (
	"context"
	"net/http"

	"api-lsp/db"
	"api-lsp/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {
	var input models.Login
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	var hashedPassword, username string
	var id int

	// ✅ Ambil username dan password dari database
	query := `SELECT username, password, id_user FROM users WHERE username = $1`
	err := db.Pool.QueryRow(context.Background(), query, input.Username).Scan(&username, &hashedPassword, &id)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password", "details": err.Error()})
		return
	}

	// ✅ Cek hash password
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// ✅ Berhasil login
	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"id":      id,
	})
}
