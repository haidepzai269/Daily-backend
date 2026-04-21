package model

import "time"

type Task struct {
	Name          string `json:"task"`
	CompletionPct int    `json:"completion_pct"`
}

type Report struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	ReportDate     string    `json:"report_date"` // YYYY-MM-DD
	SubmittedAt    time.Time `json:"submitted_at"`
	Status         string    `json:"status"` // on_time, late, exempt
	YesterdayTasks []Task    `json:"yesterday_tasks"`
	TodayPlan      string    `json:"today_plan"`
	Blockers       string    `json:"blockers"`
	ExceptionID    *string   `json:"exception_id"`
	IPAddress      *string   `json:"ip_address"`
	UserFullName   string    `json:"user_full_name,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

type SubmitReportRequest struct {
	YesterdayTasks []Task `json:"yesterday_tasks" binding:"required"`
	TodayPlan      string `json:"today_plan" binding:"required"`
	Blockers       string `json:"blockers"`
}
