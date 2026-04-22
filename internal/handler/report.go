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

func getDeadline() (int, int) {
	deadlineHour := 9
	deadlineMinute := 0
	deadlineTimeStr := os.Getenv("DEADLINE_TIME")
	if deadlineTimeStr != "" {
		fmt.Sscanf(deadlineTimeStr, "%d:%d", &deadlineHour, &deadlineMinute)
	}
	return deadlineHour, deadlineMinute
}

func GetTodayStatus(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)

	now, _ := repository.GetDBTime()
	if now.IsZero() {
		now = timeutil.NowInVN()
	}
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	res := model.TodayStatusResponse{
		IsWeekend: now.Weekday() == time.Saturday || now.Weekday() == time.Sunday,
		IsHoliday: false, // Placeholder for holiday check
	}

	// 1. Check Exception
	ex, _ := repository.FindApprovedException(claims.UserID, today)
	res.IsExceptionApproved = (ex != nil)

	// 2. Check Submission
	report, _ := repository.FindByUserDate(claims.UserID, today)
	res.HasSubmitted = (report != nil)
	res.CurrentReport = report

	// 3. Determine Phase
	deadlineHour, deadlineMinute := getDeadline()

	// Use a mock date for comparison to check if current time is after deadline
	deadline := time.Date(now.Year(), now.Month(), now.Day(), deadlineHour, deadlineMinute, 0, 0, now.Location())

	if now.Before(deadline) {
		res.FormPhase = "morning"
	} else {
		res.FormPhase = "afternoon"
	}

	// 4. Determine Permissions
	if res.IsWeekend || res.IsHoliday || res.IsExceptionApproved {
		res.CanSubmit = false
		res.CanUpdate = false
	} else {
		res.CanSubmit = !res.HasSubmitted
		res.CanUpdate = res.HasSubmitted && res.FormPhase == "afternoon"
	}

	// 5. Build Prefill (from Yesterday)
	prefill, _ := repository.BuildPrefillTasks(claims.UserID, yesterday)
	res.PrefillYesterday = prefill

	// 6. Identify Unfinished Tasks
	res.UnfinishedTasks = []model.Task{}
	for _, t := range prefill {
		if t.CompletionPct < 100 {
			res.UnfinishedTasks = append(res.UnfinishedTasks, t)
		}
	}

	// 7. Check Tomorrow
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
	hasTomorrow, _ := repository.ExistsReportToday(claims.UserID, tomorrow)
	res.CanPlanTomorrow = res.FormPhase == "afternoon" && !hasTomorrow

	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

func SubmitReport(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	
	var req model.SubmitReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"message": "Invalid request data"}})
		return
	}

	now, _ := repository.GetDBTime()
	if now.IsZero() {
		now = timeutil.NowInVN()
	}
	
	reportDate := req.ReportDate
	if reportDate == "" {
		reportDate = now.Format("2006-01-02")
	}

	// 1. Check Weekend (Skip if planning for tomorrow and tomorrow is weekend, but usually people plan Friday for Monday)
	// For simplicity, let's just check the reportDate's day
	t, _ := time.Parse("2006-01-02", reportDate)
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"message": "Ngày được chọn là cuối tuần, không cần nộp báo cáo", "code": "WEEKEND_NO_REPORT"}})
		return
	}

	// 2. Check if already submitted
	exists, _ := repository.ExistsReportToday(claims.UserID, reportDate)
	if exists {
		c.JSON(http.StatusConflict, gin.H{"success": false, "error": gin.H{"message": "Đã tồn tại báo cáo cho ngày " + reportDate}})
		return
	}

	// 3. Check Exception
	ex, _ := repository.FindApprovedException(claims.UserID, reportDate)
	var status string
	
	// 4. Check Deadline (Only apply if submitting for today)
	deadlineHour, deadlineMinute := getDeadline()

	today := now.Format("2006-01-02")
	if ex != nil {
		status = "exempt"
	} else if reportDate == today && timeutil.IsLate(now, deadlineHour, deadlineMinute) {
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
	msg := "Đã nộp báo cáo thành công"
	if status == "late" {
		penaltyAmountStr := os.Getenv("PENALTY_AMOUNT")
		penaltyAmount, _ := strconv.ParseFloat(penaltyAmountStr, 64)
		if penaltyAmount == 0 {
			penaltyAmount = 50000
		}
		reason := fmt.Sprintf("Nộp báo cáo muộn lúc %s", now.Format("15:04:05"))
		penalty, _ = repository.CreatePenalty(claims.UserID, report.ID, penaltyAmount, reportDate, reason, "late_submit")
		msg = fmt.Sprintf("Nộp muộn, ghi nhận phạt %v VNĐ", penaltyAmount)
	}

	// Realtime broadcast
	report.UserFullName = claims.FullName
	WSHub.BroadcastToRole("admin", "new_report", report)
	DashboardBroker.BroadcastJSON("stats_update", map[string]string{"date": reportDate})
	WSHub.BroadcastToRole("admin", "stats_update", map[string]string{"date": reportDate})
	WSHub.SendToUser(claims.UserID, "stats_update", map[string]string{"date": reportDate})

	// Invalidate Caches
	ctx := c.Request.Context()
	repository.DeleteCache(ctx, fmt.Sprintf("cache:user:dashboard:%s", claims.UserID))
	repository.DeleteCache(ctx, "cache:admin:dashboard:today")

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

func UpdateTodayTasks(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	
	var req model.UpdateTasksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"message": "Invalid request data"}})
		return
	}

	now, _ := repository.GetDBTime()
	if now.IsZero() {
		now = timeutil.NowInVN()
	}
	today := now.Format("2006-01-02")

	// 1. Check Phase (Only afternoon allowed)
	deadlineHour, deadlineMinute := getDeadline()
	deadline := time.Date(now.Year(), now.Month(), now.Day(), deadlineHour, deadlineMinute, 0, 0, now.Location())
	
	if now.Before(deadline) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"message": fmt.Sprintf("Chỉ được cập nhật tiến độ vào buổi chiều (sau %02d:%02d)", deadlineHour, deadlineMinute)}})
		return
	}

	// 2. Find existing report
	report, err := repository.FindByUserDate(claims.UserID, today)
	if err != nil || report == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"message": "Bạn chưa nộp báo cáo sáng nay, không thể cập nhật tiến độ"}})
		return
	}

	// 3. Update tasks
	err = repository.UpdateTodayTasks(report.ID, req.TodayTasksUpdate, now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to update progress"}})
		return
	}

	// Invalidate Caches
	repository.DeleteCache(c.Request.Context(), fmt.Sprintf("cache:user:dashboard:%s", claims.UserID))

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã cập nhật tiến độ công việc hôm nay",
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
