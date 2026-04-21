package handler

import (
	"net/http"

	"dailyreport/internal/auth"
	"dailyreport/internal/model"
	"dailyreport/internal/repository"

	"github.com/gin-gonic/gin"
)

func GetMyPenalties(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)

	penalties, err := repository.GetPenaltiesByUser(claims.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Lỗi khi lấy lịch sử phạt"}})
		return
	}

	if penalties == nil {
		penalties = []model.Penalty{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    penalties,
	})
}
