package handler

import (
	"fmt"
	"net/http"

	"dailyreport/internal/auth"
	"dailyreport/internal/model"
	"dailyreport/internal/repository"

	"github.com/gin-gonic/gin"
)

func ApplyException(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)

	var req model.ApplyExceptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"message": "Dữ liệu không hợp lệ"}})
		return
	}

	ex, err := repository.CreateException(claims.UserID, req.ExceptionDate, req.Type, req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể gửi đơn xin phép"}})
		return
	}

	ex.UserFullName = claims.FullName
	WSHub.BroadcastToRole("admin", "new_exception", ex)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã gửi đơn xin phép thành công",
		"data":    ex,
	})
}

func GetMyExceptions(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)

	exceptions, err := repository.GetExceptionsByUser(claims.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Lỗi khi lấy danh sách đơn"}})
		return
	}

	if exceptions == nil {
		exceptions = []model.Exception{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    exceptions,
	})
}

func AdminListExceptions(c *gin.Context) {
	// Role check is handled by middleware
	exceptions, err := repository.GetAllExceptions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Lỗi khi lấy danh sách đơn toàn công ty"}})
		return
	}

	if exceptions == nil {
		exceptions = []model.Exception{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    exceptions,
	})
}

func AdminReviewException(c *gin.Context) {
	adminClaims := c.MustGet("claims").(*auth.Claims)
	id := c.Param("id")

	var req model.ReviewExceptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"message": "Dữ liệu không hợp lệ"}})
		return
	}

	userID, err := repository.UpdateExceptionStatus(id, adminClaims.UserID, req.Status, req.ReviewNote)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể cập nhật trạng thái đơn"}})
		return
	}

	WSHub.SendToUser(userID, "exception_reviewed", map[string]interface{}{
		"id":          id,
		"status":      req.Status,
		"review_note": req.ReviewNote,
	})

	// Invalidate Caches
	ctx := c.Request.Context()
	repository.DeleteCache(ctx, fmt.Sprintf("cache:user:dashboard:%s", userID))
	repository.DeleteCache(ctx, fmt.Sprintf("cache:user:reports:%s", userID)) // Reports might have status changes
	repository.DeleteCache(ctx, "cache:admin:dashboard:today")
	repository.DeleteCache(ctx, "cache:admin:reports:all")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã cập nhật trạng thái đơn thành công",
	})
}
