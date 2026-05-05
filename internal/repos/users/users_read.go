package users

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// получение пользователя по id
func (db *Repo) GetUserById(ctx context.Context, userID uuid.UUID) (GetUser, error) {
	query := `
				SELECT id, name, email, password, role
				FROM rate_books.users
				WHERE id = $1
			`
	var user GetUser
	err := db.DB.QueryRowContext(ctx, query, userID).Scan(&user.Id, &user.Name, &user.Email, &user.Password, &user.Role)
	if err != nil {
		return GetUser{}, fmt.Errorf("error in GetUserById query: %w", err)
	}

	return user, nil
}

// получение пользователя по email
func (db *Repo) GetUserByEmail(ctx context.Context, userEmail string) (GetUser, error) {
	query := `
				SELECT id, name, email, password, role
				FROM rate_books.users
				WHERE email = $1
			`
	var user GetUser
	err := db.DB.QueryRowContext(ctx, query, userEmail).Scan(&user.Id, &user.Name, &user.Email, &user.Password, &user.Role)
	if err != nil {
		// Проверяем, это "запись не найдена" или реальная ошибка БД
		if err == sql.ErrNoRows {
			return GetUser{}, fmt.Errorf("No users with this email")
		}
		return GetUser{}, fmt.Errorf("error in GetUserByEmail query: %w", err)
	}

	return user, nil
}

// проверка занятости имени пользователя
func (db *Repo) CheckUserName(ctx context.Context, name string) (bool, error) {
	query := `
				SELECT EXISTS(
					SELECT 1
					FROM rate_books.users
					WHERE name = $1)
			`
	var exist bool

	err := db.DB.QueryRowContext(ctx, query, name).Scan(&exist)
	if err != nil {
		return false, fmt.Errorf("error in CheckUserName query: %w", err)
	}

	return exist, nil
}

// проверка занятости почты
func (db *Repo) CheckUserEmail(ctx context.Context, email string) (bool, error) {
	query := `
				SELECT EXISTS(
					SELECT 1
					FROM rate_books.users
					WHERE email = $1)
			`
	var exist bool

	err := db.DB.QueryRowContext(ctx, query, email).Scan(&exist)
	if err != nil {
		return false, fmt.Errorf("error in CheckUserEmail query: %w", err)
	}

	return exist, nil
}

// получение всех пользователей с фильтром на роль
func (db *Repo) GetAllUsers(ctx context.Context, role string) ([]GetUser, error) {
	query := `
				SELECT id, name, email, role
				FROM rate_books.users
				WHERE role = $1
			`
	var users []GetUser
	rows, err := db.DB.QueryContext(ctx, query, role)
	if err != nil {
		return nil, fmt.Errorf("error in GetUsersByRole query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user GetUser
		err := rows.Scan(
			&user.Id,
			&user.Name,
			&user.Email,
			&user.Role,
		)
		if err != nil {
			return nil, fmt.Errorf("error in GetUsersByRole scan: %w", err)
		}
		users = append(users, user)
	}
	return users, nil
}

// изменение роли
func (db *Repo) UpdateRole(ctx context.Context, role string, userID uuid.UUID) error {
	query := `
				UPDATE rate_books.users
				SET role = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := db.DB.ExecContext(ctx, query, role, userID)
	if err != nil {
		return fmt.Errorf("Error in UpdateRole query: %w", err)
	}

	return nil
}
