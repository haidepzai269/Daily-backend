package repository

import (
	"context"
	"dailyreport/internal/model"
)

func GetUserByEmail(email string) (*model.User, error) {
	var u model.User
	query := `SELECT id, employee_code, full_name, email, password_hash, department_id, role, is_active, avatar_url, created_at, updated_at 
	          FROM users WHERE email = $1 AND is_active = true AND deleted_at IS NULL`
	err := DB.QueryRow(context.Background(), query, email).Scan(
		&u.ID, &u.EmployeeCode, &u.FullName, &u.Email, &u.PasswordHash, &u.DepartmentID, &u.Role, &u.IsActive, &u.AvatarURL, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetUserByID(id string) (*model.User, error) {
	var u model.User
	query := `SELECT id, employee_code, full_name, email, department_id, role, is_active, avatar_url, created_at, updated_at 
	          FROM users WHERE id = $1 AND is_active = true AND deleted_at IS NULL`
	err := DB.QueryRow(context.Background(), query, id).Scan(
		&u.ID, &u.EmployeeCode, &u.FullName, &u.Email, &u.DepartmentID, &u.Role, &u.IsActive, &u.AvatarURL, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func SaveRefreshToken(userID, tokenHash string, expiresAt string) error {
	query := `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`
	_, err := DB.Exec(context.Background(), query, userID, tokenHash, expiresAt)
	return err
}

func RevokeRefreshToken(tokenHash string) error {
	query := `UPDATE refresh_tokens SET is_revoked = true WHERE token_hash = $1`
	_, err := DB.Exec(context.Background(), query, tokenHash)
	return err
}

func SoftDeleteUser(id string) error {
	query := `
		UPDATE users SET deleted_at = NOW(), is_active = false, updated_at = NOW() WHERE id = $1;
		UPDATE reports SET deleted_at = NOW(), updated_at = NOW() WHERE user_id = $1;
		UPDATE exceptions SET deleted_at = NOW(), updated_at = NOW() WHERE user_id = $1;
		UPDATE penalties SET deleted_at = NOW(), updated_at = NOW() WHERE user_id = $1;
	`
	_, err := DB.Exec(context.Background(), query, id)
	return err
}

func RestoreUser(id string) error {
	query := `
		UPDATE users SET deleted_at = NULL, is_active = true, updated_at = NOW() WHERE id = $1;
		UPDATE reports SET deleted_at = NULL, updated_at = NOW() WHERE user_id = $1;
		UPDATE exceptions SET deleted_at = NULL, updated_at = NOW() WHERE user_id = $1;
		UPDATE penalties SET deleted_at = NULL, updated_at = NOW() WHERE user_id = $1;
	`
	_, err := DB.Exec(context.Background(), query, id)
	return err
}
func ListAllUsers() ([]model.User, error) {
	query := `SELECT id, employee_code, full_name, email, department_id, role, is_active, avatar_url, created_at, updated_at, deleted_at 
	          FROM users ORDER BY created_at DESC`
	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.ID, &u.EmployeeCode, &u.FullName, &u.Email, &u.DepartmentID, &u.Role, &u.IsActive, &u.AvatarURL, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func UpdateUser(id string, fullName string, departmentID string, role string) error {
	query := `UPDATE users SET full_name = $1, department_id = $2, role = $3, updated_at = NOW() WHERE id = $4`
	_, err := DB.Exec(context.Background(), query, fullName, departmentID, role, id)
	return err
}

func ListActiveEmployees() ([]model.User, error) {
	query := `SELECT id, full_name FROM users WHERE role = 'employee' AND is_active = true AND deleted_at IS NULL`
	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.ID, &u.FullName)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

