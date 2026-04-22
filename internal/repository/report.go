package repository

import (
	"context"
	"encoding/json"
	"time"

	"dailyreport/internal/model"
)

func ExistsReportToday(userID string, date string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM reports WHERE user_id = $1 AND report_date = $2 AND deleted_at IS NULL)`
	err := DB.QueryRow(context.Background(), query, userID, date).Scan(&exists)
	return exists, err
}

func CreateReport(userID string, reportDate string, submittedAt time.Time, status string, tasks []model.Task, todayPlan, blockers, ip string) (*model.Report, error) {
	tasksJSON, err := json.Marshal(tasks)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO reports (user_id, report_date, submitted_at, status, yesterday_tasks, today_plan, blockers, ip_address, update_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0)
		RETURNING id, created_at, updated_at
	`
	
	report := &model.Report{
		UserID:         userID,
		ReportDate:     reportDate,
		SubmittedAt:    submittedAt,
		Status:         status,
		YesterdayTasks: tasks,
		TodayPlan:      todayPlan,
		Blockers:       blockers,
		UpdateCount:    0,
	}

	if ip != "" {
		report.IPAddress = &ip
	}

	var ipAddr interface{}
	if ip == "" {
		ipAddr = nil
	} else {
		ipAddr = ip
	}

	err = DB.QueryRow(context.Background(), query, userID, reportDate, submittedAt, status, tasksJSON, todayPlan, blockers, ipAddr).Scan(&report.ID, &report.CreatedAt, &report.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return report, nil
}

func FindByUserDate(userID string, date string) (*model.Report, error) {
	query := `
		SELECT id, user_id, report_date::text, submitted_at, status, yesterday_tasks, today_plan, today_tasks_update, updated_today_at, update_count, blockers, ip_address::text, created_at, updated_at
		FROM reports
		WHERE user_id = $1 AND report_date = $2 AND deleted_at IS NULL
	`
	var r model.Report
	var tasksJSON, updateJSON []byte
	err := DB.QueryRow(context.Background(), query, userID, date).Scan(
		&r.ID, &r.UserID, &r.ReportDate, &r.SubmittedAt, &r.Status, &tasksJSON, &r.TodayPlan, &updateJSON, &r.UpdatedTodayAt, &r.UpdateCount, &r.Blockers, &r.IPAddress, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(tasksJSON, &r.YesterdayTasks)
	if updateJSON != nil {
		json.Unmarshal(updateJSON, &r.TodayTasksUpdate)
	}
	return &r, nil
}

func UpdateTodayTasks(reportID string, tasks []model.Task, updatedAt time.Time) error {
	tasksJSON, err := json.Marshal(tasks)
	if err != nil {
		return err
	}

	query := `
		UPDATE reports
		SET today_tasks_update = $1, updated_today_at = $2, update_count = update_count + 1, updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`
	_, err = DB.Exec(context.Background(), query, tasksJSON, updatedAt, reportID)
	return err
}

func BuildPrefillTasks(userID string, date string) ([]model.Task, error) {
	// date is the report_date we are looking for prefill (usually today - 1)
	report, err := FindByUserDate(userID, date)
	if err != nil {
		return []model.Task{}, nil // No report found, return empty prefill
	}

	// 1. If today_tasks_update exists, use it
	if len(report.TodayTasksUpdate) > 0 {
		return report.TodayTasksUpdate, nil
	}

	// 2. Otherwise use today_plan and set completion to 0 (because they didn't update progress in the afternoon)
	if report.TodayPlan != "" {
		return []model.Task{
			{Name: report.TodayPlan, CompletionPct: 0},
		}, nil
	}

	return []model.Task{}, nil
}
func GetUserStats(userID string) (int, int, float64, error) {
	var totalReports int
	var totalPenalties int
	var avgCompletion float64

	// Count reports in current week (Monday to Sunday)
	queryReports := `
		SELECT COUNT(*)::INT FROM reports 
		WHERE user_id = $1 
		AND report_date >= date_trunc('week', current_date)
		AND deleted_at IS NULL
	`
	err := DB.QueryRow(context.Background(), queryReports, userID).Scan(&totalReports)
	if err != nil {
		return 0, 0, 0, err
	}

	// Count penalties in current week
	queryPenalties := `
		SELECT COUNT(*)::INT FROM penalties 
		WHERE user_id = $1 
		AND penalty_date >= date_trunc('week', current_date)
		AND deleted_at IS NULL
	`
	err = DB.QueryRow(context.Background(), queryPenalties, userID).Scan(&totalPenalties)
	if err != nil {
		return totalReports, 0, 0, err
	}

	// Calculate average completion pct (all time or this week, let's do this week)
	// Completion pct is inside JSONB field yesterday_tasks
	queryAvg := `
		SELECT COALESCE(AVG((task->>'completion_pct')::int), 0)::FLOAT
		FROM reports, jsonb_array_elements(yesterday_tasks) AS task
		WHERE user_id = $1 AND report_date >= date_trunc('week', current_date) AND deleted_at IS NULL
	`
	err = DB.QueryRow(context.Background(), queryAvg, userID).Scan(&avgCompletion)
	
	return totalReports, totalPenalties, avgCompletion, err
}

func GetUserReports(userID string, limit int) ([]model.Report, error) {
	query := `
		SELECT id, user_id, report_date::text, submitted_at, status, yesterday_tasks, today_plan, blockers, ip_address::text, created_at, updated_at
		FROM reports
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY report_date DESC
		LIMIT $2
	`
	rows, err := DB.Query(context.Background(), query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.Report
	for rows.Next() {
		var r model.Report
		var tasksJSON []byte
		err := rows.Scan(&r.ID, &r.UserID, &r.ReportDate, &r.SubmittedAt, &r.Status, &tasksJSON, &r.TodayPlan, &r.Blockers, &r.IPAddress, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(tasksJSON, &r.YesterdayTasks)
		reports = append(reports, r)
	}
	return reports, nil
}

func GetAdminTodayStats(date string) (int, int, int, int, error) {
	var total, onTime, late, absent int
	query := `
		SELECT 
			COUNT(*)::INT as total,
			COUNT(CASE WHEN status = 'on_time' THEN 1 END)::INT as on_time,
			COUNT(CASE WHEN status = 'late' THEN 1 END)::INT as late,
			COUNT(CASE WHEN status = 'absent' THEN 1 END)::INT as absent
		FROM reports
		WHERE report_date = $1 AND deleted_at IS NULL
	`
	err := DB.QueryRow(context.Background(), query, date).Scan(&total, &onTime, &late, &absent)
	return total, onTime, late, absent, err
}

func GetAdminTodayReports(date string) ([]model.Report, error) {
	query := `
		SELECT r.id, r.user_id, r.report_date::text, r.submitted_at, r.status, r.yesterday_tasks, r.today_plan, r.blockers, r.ip_address::text, r.created_at, r.updated_at, u.full_name
		FROM reports r
		JOIN users u ON r.user_id = u.id
		WHERE r.report_date = $1 AND r.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY r.submitted_at DESC
	`
	rows, err := DB.Query(context.Background(), query, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.Report
	for rows.Next() {
		var r model.Report
		var tasksJSON []byte
		err := rows.Scan(&r.ID, &r.UserID, &r.ReportDate, &r.SubmittedAt, &r.Status, &tasksJSON, &r.TodayPlan, &r.Blockers, &r.IPAddress, &r.CreatedAt, &r.UpdatedAt, &r.UserFullName)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(tasksJSON, &r.YesterdayTasks)
		reports = append(reports, r)
	}
	return reports, nil
}

func GetMyReports(userID string) ([]model.Report, error) {
	query := `
		SELECT id, user_id, report_date::text, submitted_at, status, yesterday_tasks, today_plan, blockers, ip_address::text, created_at, updated_at
		FROM reports
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY report_date DESC
	`
	rows, err := DB.Query(context.Background(), query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.Report
	for rows.Next() {
		var r model.Report
		var tasksJSON []byte
		err := rows.Scan(&r.ID, &r.UserID, &r.ReportDate, &r.SubmittedAt, &r.Status, &tasksJSON, &r.TodayPlan, &r.Blockers, &r.IPAddress, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(tasksJSON, &r.YesterdayTasks)
		reports = append(reports, r)
	}
	return reports, nil
}

func GetAllReports() ([]model.Report, error) {
	query := `
		SELECT r.id, r.user_id, r.report_date::text, r.submitted_at, r.status, r.yesterday_tasks, r.today_plan, r.blockers, r.ip_address::text, r.created_at, r.updated_at, u.full_name
		FROM reports r
		JOIN users u ON r.user_id = u.id
		WHERE r.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY r.report_date DESC, r.submitted_at DESC
	`
	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.Report
	for rows.Next() {
		var r model.Report
		var tasksJSON []byte
		err := rows.Scan(&r.ID, &r.UserID, &r.ReportDate, &r.SubmittedAt, &r.Status, &tasksJSON, &r.TodayPlan, &r.Blockers, &r.IPAddress, &r.CreatedAt, &r.UpdatedAt, &r.UserFullName)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(tasksJSON, &r.YesterdayTasks)
		reports = append(reports, r)
	}
	return reports, nil
}

func ListSubmittedUserIDs(date string) (map[string]bool, error) {
	query := `SELECT user_id FROM reports WHERE report_date = $1 AND deleted_at IS NULL`
	rows, err := DB.Query(context.Background(), query, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	submitted := make(map[string]bool)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err == nil {
			submitted[userID] = true
		}
	}
	return submitted, nil
}

func CreateAbsentReport(userID string, date string) (string, error) {
	query := `
		INSERT INTO reports (user_id, report_date, submitted_at, status, yesterday_tasks, today_plan, blockers, update_count)
		VALUES ($1, $2, NOW(), 'absent', '[]'::jsonb, 'Không nộp báo cáo', '', 0)
		RETURNING id
	`
	var id string
	err := DB.QueryRow(context.Background(), query, userID, date).Scan(&id)
	return id, err
}
