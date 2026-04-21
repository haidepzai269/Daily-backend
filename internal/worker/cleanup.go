package worker

import (
	"context"
	"log"
	"time"

	"dailyreport/internal/repository"
)

// StartCleanupCron runs a periodic background job to hard delete records 
// that have been soft deleted for more than 3 days.
func StartCleanupCron() {
	ticker := time.NewTicker(24 * time.Hour) // Run once a day
	go func() {
		for {
			<-ticker.C
			log.Println("[Cron] Starting hard delete cleanup job...")
			cleanupHardDeletedRecords()
			log.Println("[Cron] Finished cleanup job.")
		}
	}()
}

func cleanupHardDeletedRecords() {
	query := `
		WITH old_users AS (
			SELECT id FROM users WHERE deleted_at < NOW() - INTERVAL '3 days'
		)
		, del_penalties AS (
			DELETE FROM penalties WHERE user_id IN (SELECT id FROM old_users) OR deleted_at < NOW() - INTERVAL '3 days'
		)
		, del_exceptions AS (
			DELETE FROM exceptions WHERE user_id IN (SELECT id FROM old_users) OR deleted_at < NOW() - INTERVAL '3 days'
		)
		, del_reports AS (
			DELETE FROM reports WHERE user_id IN (SELECT id FROM old_users) OR deleted_at < NOW() - INTERVAL '3 days'
		)
		, del_refresh_tokens AS (
			DELETE FROM refresh_tokens WHERE user_id IN (SELECT id FROM old_users)
		)
		DELETE FROM users WHERE id IN (SELECT id FROM old_users);
		
		-- Also clean up old deleted departments
		DELETE FROM departments WHERE deleted_at < NOW() - INTERVAL '3 days';
	`
	
	_, err := repository.DB.Exec(context.Background(), query)
	if err != nil {
		log.Printf("[Cron] Error executing cleanup query: %v", err)
	}
}
