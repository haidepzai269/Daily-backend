package handler

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"dailyreport/internal/auth"
	"dailyreport/internal/model"
	"dailyreport/internal/repository"
	"dailyreport/pkg/timeutil"

	"github.com/gin-gonic/gin"
)

func SubmitReport(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	
	var req model.SubmitReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"message": "Invalid request data"}})
		return
	}

	// 1. Get Server-side Timestamp (DB time)
	now, err := repository.GetDBTime()
	if err != nil {
		log.Printf("Failed to get DB time, falling back to local time: %v", err)
		now = timeutil.NowInVN()
	}
	reportDate := now.Format("2006-01-02")

	// 2. Check if already submitted today
	exists, err := repository.ExistsReportToday(claims.UserID, reportDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Database error"}})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"success": false, "error": gin.H{"message": "Bạn đã nộp báo cáo ngày hôm nay rồi"}})
		return
	}

	// 3. Check Exception
	ex, _ := repository.FindApprovedException(claims.UserID, reportDate)
	var status string
	
	// 4. Check Deadline
	deadlineTimeStr := os.Getenv("DEADLINE_TIME")
	deadlineHour := 9
	deadlineMinute := 0
	if deadlineTimeStr != "" {
		fmt.Sscanf(deadlineTimeStr, "%d:%d", &deadlineHour, &deadlineMinute)
	}

	if ex != nil {
		status = "exempt"
	} else if timeutil.IsLate(now, deadlineHour, deadlineMinute) {
		status = "late"
	} else {
		status = "on_time"
	}

	ip := c.ClientIP()

	// 5. Create Report
	report, err := repository.CreateReport(claims.UserID, reportDate, now, status, req.YesterdayTasks, req.TodayPlan, req.Blockers, ip)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to create report"}})
		return
	}

	// 6. Create Penalty if late
	var penalty *model.Penalty
	msg := "Đã nộp báo cáo đúng giờ"
	if status == "exempt" {
		msg = "Nộp muộn nhưng đã được miễn phạt (đã có đơn xin phép được duyệt)"
	} else if status == "late" {
		penaltyAmountStr := os.Getenv("PENALTY_AMOUNT")
		penaltyAmount, _ := strconv.ParseFloat(penaltyAmountStr, 64)
		if penaltyAmount == 0 {
			penaltyAmount = 50000 // Default 50k
		}
		reason := fmt.Sprintf("Nộp báo cáo muộn lúc %s", now.Format("15:04:05"))
		penalty, _ = repository.CreatePenalty(claims.UserID, report.ID, penaltyAmount, reportDate, reason)
		msg = fmt.Sprintf("Nộp muộn, ghi nhận phạt %s VNĐ", penaltyAmountStr)
	}

	report.UserFullName = claims.FullName
	WSHub.BroadcastToRole("admin", "new_report", report)
	WSHub.SendToUser(claims.UserID, "report_submitted", report)

	// Invalidate Caches
	ctx := c.Request.Context()
	repository.DeleteCache(ctx, fmt.Sprintf("cache:user:dashboard:%s", claims.UserID))
	repository.DeleteCache(ctx, fmt.Sprintf("cache:user:reports:%s", claims.UserID))
	repository.DeleteCache(ctx, "cache:admin:dashboard:today")
	repository.DeleteCache(ctx, "cache:admin:reports:all")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": msg,
		"data": gin.H{
			"report": report,
			"discipline": gin.H{
				"status":  status,
				"penalty": penalty,
			},
		},
	})
}
func GetDashboardData(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	cacheKey := fmt.Sprintf("cache:user:dashboard:%s", claims.UserID)

	var cachedData gin.H
	if err := repository.GetCache(c.Request.Context(), cacheKey, &cachedData); err == nil {
		c.JSON(http.StatusOK, cachedData)
		return
	}

	reports, penalties, avgComp, err := repository.GetUserStats(claims.UserID)
	if err != nil {
		log.Printf("Error fetching stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to fetch stats"}})
		return
	}

	recentReports, err := repository.GetUserReports(claims.UserID, 5)
	if err != nil {
		log.Printf("Error fetching recent reports: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to fetch recent reports"}})
		return
	}

	now, err := repository.GetDBTime()
	if err != nil {
		now = timeutil.NowInVN()
	}
	serverDate := now.Format("2006-01-02")

	response := gin.H{
		"success": true,
		"data": gin.H{
			"server_date": serverDate,
			"stats": gin.H{
				"total_reports":   reports,
				"total_penalties": penalties,
				"avg_completion":  avgComp,
			},
			"recent_reports": recentReports,
		},
	}

	// Cache for 10 minutes
	repository.SetCache(c.Request.Context(), cacheKey, response, 10*time.Minute)

	c.JSON(http.StatusOK, response)
}

func GetMyReports(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	cacheKey := fmt.Sprintf("cache:user:reports:%s", claims.UserID)

	var cachedReports []model.Report
	if err := repository.GetCache(c.Request.Context(), cacheKey, &cachedReports); err == nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    cachedReports,
		})
		return
	}

	reports, err := repository.GetMyReports(claims.UserID)
	if err != nil {
		log.Printf("Error fetching my reports: %v", err)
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
