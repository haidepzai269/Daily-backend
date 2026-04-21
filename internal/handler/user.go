package handler

import (
	"net/http"

	"dailyreport/internal/repository"

	"github.com/gin-gonic/gin"
)

// DeleteUser performs a soft delete on a user and cascades to their related records
func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	err := repository.SoftDeleteUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể xóa nhân viên"}})
		return
	}

	WSHub.BroadcastToRole("admin", "user_updated", nil)
	
	// Invalidate Admin Caches as reports might disappear/reappear
	ctx := c.Request.Context()
	repository.DeleteCache(ctx, "cache:admin:dashboard:today")
	repository.DeleteCache(ctx, "cache:admin:reports:all")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã xóa nhân viên thành công (Soft Delete)",
	})
}

// RestoreUser restores a soft-deleted user
func RestoreUser(c *gin.Context) {
	id := c.Param("id")

	err := repository.RestoreUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể khôi phục nhân viên"}})
		return
	}

	WSHub.BroadcastToRole("admin", "user_updated", nil)

	// Invalidate Admin Caches
	ctx := c.Request.Context()
	repository.DeleteCache(ctx, "cache:admin:dashboard:today")
	repository.DeleteCache(ctx, "cache:admin:reports:all")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã khôi phục nhân viên thành công",
	})
}

func ListUsers(c *gin.Context) {
	users, err := repository.ListAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể lấy danh sách nhân viên"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    users,
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		FullName     string `json:"full_name"`
		DepartmentID string `json:"department_id"`
		Role         string `json:"role"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"message": "Dữ liệu không hợp lệ"}})
		return
	}

	err := repository.UpdateUser(id, req.FullName, req.DepartmentID, req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể cập nhật thông tin"}})
		return
	}

	// Gửi thông báo WebSocket cho user bị thay đổi để họ cập nhật Profile
	WSHub.SendToUser(id, "profile_updated", nil)
	// Gửi thông báo cho Admin để cập nhật danh sách
	WSHub.BroadcastToRole("admin", "user_updated", nil)

	// Invalidate Caches
	ctx := c.Request.Context()
	repository.DeleteCache(ctx, "cache:admin:dashboard:today")
	repository.DeleteCache(ctx, "cache:admin:reports:all")
	repository.DeleteCache(ctx, "cache:user:dashboard:"+id) // Clear updated user's dashboard

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Cập nhật thông tin thành công",
	})
}


