package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"time"

	"dailyreport/internal/auth"
	"dailyreport/internal/model"
	"dailyreport/internal/repository"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Login BindJSON Error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"message": "Invalid request"}})
		return
	}

	log.Printf("Login attempt for email: %s\n", req.Email)

	user, err := repository.GetUserByEmail(req.Email)
	if err != nil {
		log.Printf("GetUserByEmail Error for %s: %v\n", req.Email, err)
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"message": "Invalid credentials"}})
		return
	}

	log.Printf("User found: %s (ID: %s)\n", user.Email, user.ID)

	if !auth.CheckPasswordHash(req.Password, user.PasswordHash) {
		log.Printf("Password hash mismatch for user: %s\n", req.Email)
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"message": "Invalid credentials"}})
		return
	}

	log.Printf("Login successful for user: %s\n", req.Email)

	accessToken, refreshToken, err := auth.GenerateTokenPair(user.ID, user.Role, user.Email, user.FullName)
	if err != nil {
		log.Printf("GenerateTokenPair Error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Could not generate tokens"}})
		return
	}

	// Save refresh token to DB (hashed)
	hash := sha256.Sum256([]byte(refreshToken))
	tokenHash := hex.EncodeToString(hash[:])
	expiresAt := time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339)

	_ = repository.SaveRefreshToken(user.ID, tokenHash, expiresAt)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
			"user":          user,
		},
	})
}

func GetMe(c *gin.Context) {
	claims, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"message": "Unauthorized"}})
		return
	}

	userClaims := claims.(*auth.Claims)
	user, err := repository.GetUserByID(userClaims.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"message": "User not found"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

func CheckEmail(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Email không đúng định dạng"})
		return
	}

	exists, err := repository.CheckBloomFilter(c.Request.Context(), repository.UserBloomKey, req.Email)
	if err != nil {
		log.Printf("CheckBloomFilter error: %v\n", err)
		// If error, assume it might exist to avoid blocking real users
		c.JSON(http.StatusOK, gin.H{"success": true, "exists": true})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"exists":  exists,
	})
}
