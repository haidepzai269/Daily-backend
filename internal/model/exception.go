package model

import "time"

type Exception struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	UserFullName  string     `json:"user_full_name,omitempty"`
	ExceptionDate string     `json:"exception_date"`
	Type          string     `json:"type"` // sick_leave, annual_leave, late_approved, other
	Reason        string     `json:"reason"`
	Status        string     `json:"status"` // pending, approved, rejected
	ReviewedBy    *string    `json:"reviewed_by"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	ReviewNote    *string    `json:"review_note"`
	AttachmentURL *string    `json:"attachment_url"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
}

type ApplyExceptionRequest struct {
	ExceptionDate string `json:"exception_date" binding:"required"`
	Type          string `json:"type" binding:"required"`
	Reason        string `json:"reason" binding:"required"`
}

type ReviewExceptionRequest struct {
	Status     string `json:"status" binding:"required"` // approved, rejected
	ReviewNote string `json:"review_note"`
}
