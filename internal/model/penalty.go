package model

import "time"

type Penalty struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"`
	UserFullName string     `json:"user_full_name,omitempty"`
	ReportID     string     `json:"report_id"`
	Amount       float64    `json:"amount"`
	PenaltyDate  string     `json:"penalty_date"`
	PenaltyType  string     `json:"penalty_type"` // late_submit, absent
	Reason       string     `json:"reason"`
	IsWaived     bool       `json:"is_waived"`
	WaivedBy     *string    `json:"waived_by"`
	WaivedAt     *time.Time `json:"waived_at"`
	WaivedNote   *string    `json:"waived_note"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}
