package repository

import (
	"context"
	"dailyreport/internal/model"
)

func CreateException(userID, exDate, exType, reason string) (*model.Exception, error) {
	query := `
		INSERT INTO exceptions (user_id, exception_date, type, reason)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, created_at, updated_at
	`
	ex := &model.Exception{
		UserID:        userID,
		ExceptionDate: exDate,
		Type:          exType,
		Reason:        reason,
	}

	err := DB.QueryRow(context.Background(), query, userID, exDate, exType, reason).Scan(
		&ex.ID, &ex.Status, &ex.CreatedAt, &ex.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return ex, nil
}

func GetExceptionsByUser(userID string) ([]model.Exception, error) {
	query := `
		SELECT e.id, e.user_id, u.full_name, e.exception_date::text, e.type, e.reason, e.status, e.reviewed_by, e.reviewed_at, e.review_note, e.created_at, e.updated_at
		FROM exceptions e
		JOIN users u ON e.user_id = u.id
		WHERE e.user_id = $1 AND e.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY e.created_at DESC
	`
	rows, err := DB.Query(context.Background(), query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exceptions []model.Exception
	for rows.Next() {
		var ex model.Exception
		err := rows.Scan(
			&ex.ID, &ex.UserID, &ex.UserFullName, &ex.ExceptionDate, &ex.Type, &ex.Reason, &ex.Status,
			&ex.ReviewedBy, &ex.ReviewedAt, &ex.ReviewNote, &ex.CreatedAt, &ex.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		exceptions = append(exceptions, ex)
	}
	return exceptions, nil
}

func GetAllExceptions() ([]model.Exception, error) {
	query := `
		SELECT e.id, e.user_id, u.full_name, e.exception_date::text, e.type, e.reason, e.status, e.reviewed_by, e.reviewed_at, e.review_note, e.created_at, e.updated_at
		FROM exceptions e
		JOIN users u ON e.user_id = u.id
		WHERE e.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY e.created_at DESC
	`
	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exceptions []model.Exception
	for rows.Next() {
		var ex model.Exception
		err := rows.Scan(
			&ex.ID, &ex.UserID, &ex.UserFullName, &ex.ExceptionDate, &ex.Type, &ex.Reason, &ex.Status,
			&ex.ReviewedBy, &ex.ReviewedAt, &ex.ReviewNote, &ex.CreatedAt, &ex.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		exceptions = append(exceptions, ex)
	}
	return exceptions, nil
}

func UpdateExceptionStatus(id, adminID, status, note string) (string, error) {
	query := `
		UPDATE exceptions
		SET status = $1, reviewed_by = $2, review_note = $3, reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $4
		RETURNING user_id
	`
	var userID string
	err := DB.QueryRow(context.Background(), query, status, adminID, note, id).Scan(&userID)
	return userID, err
}

func FindApprovedException(userID, date string) (*model.Exception, error) {
	query := `
		SELECT id, type, reason
		FROM exceptions WHERE user_id = $1 AND exception_date = $2 AND status = 'approved' AND deleted_at IS NULL
		LIMIT 1
	`
	var ex model.Exception
	err := DB.QueryRow(context.Background(), query, userID, date).Scan(&ex.ID, &ex.Type, &ex.Reason)
	if err != nil {
		return nil, err
	}
	return &ex, nil
}

func ListApprovedExceptionsForDate(date string) (map[string]bool, error) {
	query := `SELECT user_id FROM exceptions WHERE exception_date = $1 AND status = 'approved' AND deleted_at IS NULL`
	rows, err := DB.Query(context.Background(), query, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exempted := make(map[string]bool)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err == nil {
			exempted[userID] = true
		}
	}
	return exempted, nil
}
