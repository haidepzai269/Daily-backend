package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"dailyreport/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func ExportReports(c *gin.Context) {
	reports, err := repository.GetAllReports()
	if err != nil {
		log.Printf("Error fetching reports for export: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "Không thể lấy dữ liệu báo cáo"}})
		return
	}

	log.Printf("Exporting %d reports to Excel", len(reports))

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	sheetName := "Báo cáo hàng ngày"
	f.SetSheetName("Sheet1", sheetName)
	f.SetActiveSheet(0)

	// Set Headers
	headers := []string{"STT", "Nhân viên", "Ngày báo cáo", "Thời gian nộp", "Trạng thái", "Việc hôm qua (Hoàn thành %)", "Kế hoạch hôm nay", "Khó khăn (Blockers)"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	// Style for header
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#CCCCCC"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	f.SetRowStyle(sheetName, 1, 1, headerStyle)

	// Style for data rows (wrap text)
	dataStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	// Fill Data
	for i, r := range reports {
		row := i + 2
		
		// Format tasks
		var tasksStr []string
		for _, t := range r.YesterdayTasks {
			tasksStr = append(tasksStr, fmt.Sprintf("- %s (%d%%)", t.Name, t.CompletionPct))
		}
		yesterdayTasks := strings.Join(tasksStr, "\n")

		statusText := "Đúng hạn"
		if r.Status == "late" {
			statusText = "Muộn"
		}

		f.SetCellValue(sheetName, "A"+strconv.Itoa(row), i+1)
		f.SetCellValue(sheetName, "B"+strconv.Itoa(row), r.UserFullName)
		f.SetCellValue(sheetName, "C"+strconv.Itoa(row), r.ReportDate)
		f.SetCellValue(sheetName, "D"+strconv.Itoa(row), r.SubmittedAt.Format("15:04:05 02-01-2006"))
		f.SetCellValue(sheetName, "E"+strconv.Itoa(row), statusText)
		f.SetCellValue(sheetName, "F"+strconv.Itoa(row), yesterdayTasks)
		f.SetCellValue(sheetName, "G"+strconv.Itoa(row), r.TodayPlan)
		f.SetCellValue(sheetName, "H"+strconv.Itoa(row), r.Blockers)

		// Apply data style to each cell in the row
		for col := 1; col <= len(headers); col++ {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellStyle(sheetName, cell, cell, dataStyle)
		}
	}

	// Auto fit columns (simple version)
	f.SetColWidth(sheetName, "A", "A", 5)
	f.SetColWidth(sheetName, "B", "B", 20)
	f.SetColWidth(sheetName, "C", "C", 15)
	f.SetColWidth(sheetName, "D", "D", 20)
	f.SetColWidth(sheetName, "E", "E", 12)
	f.SetColWidth(sheetName, "F", "H", 40)

	// Serve the file
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=bao_cao_hang_ngay.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache")

	if err := f.Write(c.Writer); err != nil {
		log.Printf("Error writing excel to response: %v", err)
	}
}
