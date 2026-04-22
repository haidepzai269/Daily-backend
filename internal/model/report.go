package model

import "time"

type Task struct {
	Name          string `json:"task"`
	CompletionPct int    `json:"completion_pct"`
}

type Report struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id"`
	ReportDate       string     `json:"report_date"` // YYYY-MM-DD
	SubmittedAt      time.Time  `json:"submitted_at"`
	Status           string     `json:"status"` // on_time, late, exempt, absent
	YesterdayTasks   []Task     `json:"yesterday_tasks"`
	TodayPlan        string     `json:"today_plan"`
	TodayTasksUpdate []Task     `json:"today_tasks_update"`
	UpdatedTodayAt   *time.Time `json:"updated_today_at"`
	UpdateCount      int        `json:"update_count"`
	Blockers         string     `json:"blockers"`
	ExceptionID      *string    `json:"exception_id"`
	IPAddress        *string    `json:"ip_address"`
	UserFullName     string     `json:"user_full_name,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
}

type SubmitReportRequest struct {
	ReportDate     string `json:"report_date"` // Optional, defaults to today
	YesterdayTasks []Task `json:"yesterday_tasks" binding:"required"`
	TodayPlan      string `json:"today_plan" binding:"required"`
	Blockers       string `json:"blockers"`
}

type UpdateTasksRequest struct {
	TodayTasksUpdate []Task `json:"today_tasks_update" binding:"required"`
}

type TodayStatusResponse struct {
	IsWeekend           bool    `json:"is_weekend"`
	IsHoliday           bool    `json:"is_holiday"`
	IsExceptionApproved bool    `json:"is_exception_approved"`
	CanSubmit           bool    `json:"can_submit"`
	CanUpdate           bool    `json:"can_update"`
	CanPlanTomorrow     bool    `json:"can_plan_tomorrow"`
	HasSubmitted        bool    `json:"has_submitted"`
	FormPhase           string  `json:"form_phase"` // morning, afternoon
	PrefillYesterday    []Task  `json:"prefill_yesterday"`
	UnfinishedTasks     []Task  `json:"unfinished_tasks"`
	CurrentReport       *Report `json:"current_report,omitempty"`
}
