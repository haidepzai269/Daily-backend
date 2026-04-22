package handler

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"dailyreport/internal/auth"
	"dailyreport/internal/model"
	"dailyreport/internal/repository"
	"dailyreport/pkg/timeutil"

	"github.com/gin-gonic/gin"
)

func GetAdminDashboardData(c *gin.Context) {
	cacheKey := "cache:admin:dashboard:today"

	var cachedData gin.H
	if err := repository.GetCache(c.Request.Context(), cacheKey, &cachedData); err == nil {
		c.JSON(http.StatusOK, cachedData)
		return
	}

	now, err := repository.GetDBTime()
	if err != nil {
		now = timeutil.NowInVN()
	}
	serverDate := now.Format("2006-01-02")

	total, onTime, late, absent, err := repository.GetAdminTodayStats(serverDate)
	if err != nil {
		log.Printf("Error fetching admin stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to fetch stats"}})
		return
	}

	reports, err := repository.GetAdminTodayReports(serverDate)
	if err != nil {
		log.Printf("Error fetching admin reports: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to fetch reports"}})
		return
	}

	// If no reports, the array might be nil, let's make it an empty array to be safe
	if reports == nil {
		reports = []model.Report{} 
	}

	response := gin.H{
		"success": true,
		"data": gin.H{
			"stats": gin.H{
				"total":   total,
				"onTime":  onTime,
				"late":    late,
				"absent":  absent,
			},
			"reports": reports,
		},
	}

	// Admin dashboard changes frequently, cache for only 1 minute
	repository.SetCache(c.Request.Context(), cacheKey, response, 1*time.Minute)

	c.JSON(http.StatusOK, response)
}

func GetAdminReports(c *gin.Context) {
	cacheKey := "cache:admin:reports:all"

	var cachedReports []model.Report
	if err := repository.GetCache(c.Request.Context(), cacheKey, &cachedReports); err == nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    cachedReports,
		})
		return
	}

	reports, err := repository.GetAllReports()
	if err != nil {
		log.Printf("Error fetching all reports: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to fetch reports"}})
		return
	}

	if reports == nil {
		reports = []model.Report{}
	}

	// Cache for 10 minutes
	repository.SetCache(c.Request.Context(), cacheKey, reports, 10*time.Minute)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": reports,
	})
}

func GetAdminPenaltyStats(c *gin.Context) {
	total, waived, err := repository.GetPenaltyStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Lỗi khi lấy thống kê quỹ phạt"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"total_amount":  total,
			"waived_amount": waived,
			"active_amount": total - waived,
		},
	})
}

func GetAdminPenalties(c *gin.Context) {
	penalties, err := repository.ListAllPenalties()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Lỗi khi lấy danh sách phạt"}})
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

func WaivePenalty(c *gin.Context) {
	adminClaims := c.MustGet("claims").(*auth.Claims)
	id := c.Param("id")

	var req struct {
		Note string `json:"note"`
	}
	c.ShouldBindJSON(&req)

	// Tìm userID của đơn phạt trước khi xóa để gửi WS
	var userID string
	err := repository.DB.QueryRow(c, "SELECT user_id FROM penalties WHERE id = $1", id).Scan(&userID)
	if err == nil {
		repository.WaivePenalty(id, adminClaims.UserID, req.Note)
		WSHub.SendToUser(userID, "penalty_waived", nil)
		WSHub.BroadcastToRole("admin", "penalty_waived", nil)

		// Invalidate Caches
		ctx := c.Request.Context()
		repository.DeleteCache(ctx, fmt.Sprintf("cache:user:dashboard:%s", userID))
		repository.DeleteCache(ctx, "cache:admin:dashboard:today")
		// (Optional) If reports list shows penalty status, you might want to clear reports cache too
		repository.DeleteCache(ctx, fmt.Sprintf("cache:user:reports:%s", userID))
		repository.DeleteCache(ctx, "cache:admin:reports:all")
	} else {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"message": "Không tìm thấy đơn phạt"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã xóa phạt thành công",
	})
}
