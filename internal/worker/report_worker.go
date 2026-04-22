package worker

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"dailyreport/internal/handler"
	"dailyreport/internal/repository"

	"github.com/robfig/cron/v3"
)

func StartReportWorker() {
	// Asia/Ho_Chi_Minh location
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		log.Printf("Failed to load timezone: %v, using local", err)
		loc = time.Local
	}

	c := cron.New(cron.WithLocation(loc))

	// 1. Every day at 00:00: Process Absent Penalties for the day that just ended
	_, err = c.AddFunc("0 0 * * *", func() {
		log.Println("[Cron] Processing Absent Penalties...")
		ProcessAbsentPenalties()
	})
	if err != nil {
		log.Printf("Failed to schedule absent penalty job: %v", err)
	}

	// 2. Every day at 00:00: Broadcast day_changed event via SSE/WS
	_, err = c.AddFunc("0 0 * * *", func() {
		now, _ := repository.GetDBTime()
		if now.IsZero() {
			now = time.Now().In(loc)
		}
		newDate := now.Format("2006-01-02")
		
		handler.DashboardBroker.BroadcastJSON("day_changed", map[string]string{
			"new_date": newDate,
		})
		handler.WSHub.BroadcastJSON("day_changed", map[string]string{
			"new_date": newDate,
		})
	})
	if err != nil {
		log.Printf("Failed to schedule day_changed broadcast: %v", err)
	}

	c.Start()
	log.Println("[Worker] Report Worker started successfully")
}

func ProcessAbsentPenalties() {
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	now, _ := repository.GetDBTime()
	if now.IsZero() {
		now = time.Now().In(loc)
	}
	// We check for the day that just ended (Yesterday)
	yesterday := now.AddDate(0, 0, -1)
	
	// Skip Saturday (6) and Sunday (0)
	weekday := yesterday.Weekday()
	if weekday == time.Saturday || weekday == time.Sunday {
		log.Printf("[Cron] Skipping absent check for weekend: %s", yesterday.Format("2006-01-02"))
		return
	}

	dateStr := yesterday.Format("2006-01-02")
	log.Printf("[Cron] Checking absences for date: %s", dateStr)

	// 1. Get all active employees
	employees, err := repository.ListActiveEmployees()
	if err != nil {
		log.Printf("[Cron] Error listing employees: %v", err)
		return
	}

	// 2. Get who already submitted
	submitted, err := repository.ListSubmittedUserIDs(dateStr)
	if err != nil {
		log.Printf("[Cron] Error listing submitted users: %v", err)
		return
	}

	// 3. Get who has approved exceptions
	exempted, err := repository.ListApprovedExceptionsForDate(dateStr)
	if err != nil {
		log.Printf("[Cron] Error listing exceptions: %v", err)
		return
	}

	// 4. Process each employee
	penaltyAmountStr := os.Getenv("PENALTY_AMOUNT")
	penaltyAmount, _ := strconv.ParseFloat(penaltyAmountStr, 64)
	if penaltyAmount == 0 {
		penaltyAmount = 50000
	}

	for _, emp := range employees {
		if submitted[emp.ID] {
			continue // Already submitted
		}
		if exempted[emp.ID] {
			continue // Has approved leave
		}

		// Create Absent Report and Penalty
		log.Printf("[Cron] User %s (%s) is absent", emp.FullName, emp.ID)
		
		reportID, err := repository.CreateAbsentReport(emp.ID, dateStr)
		if err != nil {
			log.Printf("[Cron] Error creating absent report for %s: %v", emp.ID, err)
			continue
		}

		reason := fmt.Sprintf("Không nộp báo cáo ngày %s", dateStr)
		_, err = repository.CreatePenalty(emp.ID, reportID, penaltyAmount, dateStr, reason, "absent")
		if err != nil {
			log.Printf("[Cron] Error creating absent penalty for %s: %v", emp.ID, err)
		}
	}

	// Invalidate Admin Cache
	repository.DeleteCache(context.Background(), "cache:admin:dashboard:today")
	repository.DeleteCache(context.Background(), "cache:admin:reports:all")
	
	// Broadcast update to admin
	handler.DashboardBroker.BroadcastJSON("stats_update", map[string]string{"date": dateStr})
	handler.WSHub.BroadcastToRole("admin", "stats_update", map[string]string{"date": dateStr})
}
