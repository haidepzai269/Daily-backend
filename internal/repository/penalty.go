package repository

import (
	"context"

	"dailyreport/internal/model"
)

func CreatePenalty(userID, reportID string, amount float64, penaltyDate string, reason string, pType string) (*model.Penalty, error) {
	query := `
		INSERT INTO penalties (user_id, report_id, amount, penalty_date, reason, penalty_type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, is_waived, created_at, updated_at
	`
	
	penalty := &model.Penalty{
		UserID:      userID,
		ReportID:    reportID,
		Amount:      amount,
		PenaltyDate: penaltyDate,
		Reason:      reason,
		PenaltyType: pType,
	}

	err := DB.QueryRow(context.Background(), query, userID, reportID, amount, penaltyDate, reason, pType).Scan(
		&penalty.ID, &penalty.IsWaived, &penalty.CreatedAt, &penalty.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return penalty, nil
}

func ListAllPenalties() ([]model.Penalty, error) {
	query := `
		SELECT p.id, p.user_id, u.full_name, p.penalty_date::text, p.amount, p.reason, p.is_waived, p.created_at
		FROM penalties p
		JOIN users u ON p.user_id = u.id
		WHERE p.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY p.created_at DESC
	`
	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var penalties []model.Penalty
	for rows.Next() {
		var p model.Penalty
		err := rows.Scan(&p.ID, &p.UserID, &p.UserFullName, &p.PenaltyDate, &p.Amount, &p.Reason, &p.IsWaived, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		penalties = append(penalties, p)
	}
	return penalties, nil
}

func WaivePenalty(id, adminID, note string) error {
	query := `
		UPDATE penalties
		SET is_waived = TRUE, waived_by = $1, waived_note = $2, waived_at = NOW(), updated_at = NOW()
		WHERE id = $3
	`
	_, err := DB.Exec(context.Background(), query, adminID, note, id)
	return err
}

func GetPenaltyStats() (total float64, totalWaived float64, err error) {
	query := `
		SELECT 
			COALESCE(SUM(amount), 0) as total,
			COALESCE(SUM(CASE WHEN is_waived THEN amount ELSE 0 END), 0) as waived
		FROM penalties
		WHERE deleted_at IS NULL
	`
	err = DB.QueryRow(context.Background(), query).Scan(&total, &totalWaived)
	return
}

func GetPenaltiesByUser(userID string) ([]model.Penalty, error) {
	query := `
		SELECT id, penalty_date::text, amount, reason, is_waived, created_at
		FROM penalties
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`
	rows, err := DB.Query(context.Background(), query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var penalties []model.Penalty
	for rows.Next() {
		var p model.Penalty
		err := rows.Scan(&p.ID, &p.PenaltyDate, &p.Amount, &p.Reason, &p.IsWaived, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		penalties = append(penalties, p)
	}
	return penalties, nil
}
