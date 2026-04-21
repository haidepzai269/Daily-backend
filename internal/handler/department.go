package handler

import (
	"net/http"

	"dailyreport/internal/repository"

	"github.com/gin-gonic/gin"
)

func GetDepartments(c *gin.Context) {
	depts, err := repository.GetAllDepartments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Failed to fetch departments"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    depts,
	})
}

func DeleteDepartment(c *gin.Context) {
	id := c.Param("id")

	err := repository.SoftDeleteDepartment(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể xóa phòng ban"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã xóa phòng ban thành công (Soft Delete)",
	})
}

func RestoreDepartment(c *gin.Context) {
	id := c.Param("id")

	err := repository.RestoreDepartment(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể khôi phục phòng ban"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Đã khôi phục phòng ban thành công",
	})
}

func ListDepartmentsAdmin(c *gin.Context) {
	depts, err := repository.AdminListDepartments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể lấy danh sách phòng ban"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    depts,
	})
}


