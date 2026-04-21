package repository

import (
	"context"
	"dailyreport/internal/model"
)

func GetAllDepartments() ([]model.Department, error) {
	var depts []model.Department
	query := `SELECT id, name, code, description, is_active, created_at, updated_at FROM departments WHERE deleted_at IS NULL ORDER BY name ASC`
	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var d model.Department
		if err := rows.Scan(&d.ID, &d.Name, &d.Code, &d.Description, &d.IsActive, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		depts = append(depts, d)
	}
	return depts, nil
}

func SoftDeleteDepartment(id string) error {
	query := `UPDATE departments SET deleted_at = NOW(), is_active = false, updated_at = NOW() WHERE id = $1`
	_, err := DB.Exec(context.Background(), query, id)
	return err
}

func RestoreDepartment(id string) error {
	query := `UPDATE departments SET deleted_at = NULL, is_active = true, updated_at = NOW() WHERE id = $1`
	_, err := DB.Exec(context.Background(), query, id)
	return err
}
func AdminListDepartments() ([]model.Department, error) {
	var depts []model.Department
	query := `SELECT id, name, code, description, is_active, created_at, updated_at, deleted_at FROM departments ORDER BY created_at DESC`
	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var d model.Department
		if err := rows.Scan(&d.ID, &d.Name, &d.Code, &d.Description, &d.IsActive, &d.CreatedAt, &d.UpdatedAt, &d.DeletedAt); err != nil {
			return nil, err
		}
		depts = append(depts, d)
	}
	return depts, nil
}
