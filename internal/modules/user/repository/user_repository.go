package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*domain.UserWithRole, error)
	GetUserByID(ctx context.Context, id int) (*domain.UserWithRole, error)
	GetUserSettings(ctx context.Context, userID int) (*domain.UserSettings, error)
	UpsertUserSettings(ctx context.Context, settings *domain.UserSettings) error
	CreateUser(ctx context.Context, user *domain.User) error
	UpdateUser(ctx context.Context, user *domain.User) error
	DeleteUser(ctx context.Context, id int) error
	GetUsers(ctx context.Context, limit, offset int) ([]domain.UserWithRole, error)
	CountUsers(ctx context.Context) (int, error)
	GetUsersByRoles(ctx context.Context, roles []string, limit, offset int) ([]domain.UserWithRole, error)
	CountUsersByRoles(ctx context.Context, roles []string) (int, error)
}

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &userRepository{pool: pool}
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*domain.UserWithRole, error) {
	query := `
		SELECT 
			u.id, u.email, u.password, u.name, u.role_id,
			r.name as role_name, u.created_at, u.updated_at
		FROM users u
		JOIN roles r ON u.role_id = r.id
		WHERE u.email = $1
		LIMIT 1
	`

	var user domain.UserWithRole
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.RoleID,
		&user.RoleName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("пользователь с email %s не найден", email)
		}
		return nil, fmt.Errorf("ошибка при получении пользователя: %w", err)
	}

	return &user, nil
}

func (r *userRepository) GetUserByID(ctx context.Context, id int) (*domain.UserWithRole, error) {
	query := `
		SELECT 
			u.id, u.email, u.password, u.name, u.role_id,
			r.name as role_name, u.created_at, u.updated_at
		FROM users u
		JOIN roles r ON u.role_id = r.id
		WHERE u.id = $1
		LIMIT 1
	`

	var user domain.UserWithRole
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.RoleID,
		&user.RoleName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("пользователь с ID %d не найден", id)
		}
		return nil, fmt.Errorf("ошибка при получении пользователя: %w", err)
	}

	return &user, nil
}

func (r *userRepository) GetUserSettings(ctx context.Context, userID int) (*domain.UserSettings, error) {
	query := `
		SELECT
			user_id, default_scope, default_sort_by, page_size, auto_refresh_sec, interface_language, created_at, updated_at
		FROM user_settings
		WHERE user_id = $1
		LIMIT 1
	`

	var settings domain.UserSettings
	var createdAt time.Time
	var updatedAt time.Time

	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&settings.UserID,
		&settings.DefaultScope,
		&settings.DefaultSortBy,
		&settings.PageSize,
		&settings.AutoRefreshSec,
		&settings.InterfaceLang,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get user settings: %w", err)
	}

	settings.CreatedAt = &createdAt
	settings.UpdatedAt = &updatedAt

	return &settings, nil
}

func (r *userRepository) UpsertUserSettings(ctx context.Context, settings *domain.UserSettings) error {
	query := `
		INSERT INTO user_settings (user_id, default_scope, default_sort_by, page_size, auto_refresh_sec, interface_language)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO UPDATE
		SET
			default_scope = EXCLUDED.default_scope,
			default_sort_by = EXCLUDED.default_sort_by,
			page_size = EXCLUDED.page_size,
			auto_refresh_sec = EXCLUDED.auto_refresh_sec,
			interface_language = EXCLUDED.interface_language,
			updated_at = NOW()
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		settings.UserID,
		settings.DefaultScope,
		settings.DefaultSortBy,
		settings.PageSize,
		settings.AutoRefreshSec,
		settings.InterfaceLang,
	)
	if err != nil {
		return fmt.Errorf("upsert user settings: %w", err)
	}

	return nil
}

func (r *userRepository) CreateUser(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (email, password, name, role_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	return r.pool.QueryRow(ctx, query,
		user.Email, user.Password, user.Name, user.RoleID,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	query := `
        UPDATE users
        SET
            email = $1,
            password = $2,
            name = $3,
            role_id = $4,
            updated_at = NOW()
        WHERE id = $5
        RETURNING updated_at
    `

	return r.pool.QueryRow(
		ctx,
		query,
		user.Email,
		user.Password,
		user.Name,
		user.RoleID,
		user.ID,
	).Scan(&user.UpdatedAt)
}

func (r *userRepository) DeleteUser(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("ошибка удаления пользователя: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("пользователь с ID %d не найден", id)
	}

	return nil
}

func (r *userRepository) GetUsers(ctx context.Context, limit, offset int) ([]domain.UserWithRole, error) {
	query := `
		SELECT 
			u.id, u.email, u.password, u.name, u.role_id,
			r.name as role_name, u.created_at, u.updated_at
		FROM users u
		JOIN roles r ON u.role_id = r.id
		ORDER BY u.id
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении списка пользователей: %w", err)
	}
	defer rows.Close()

	var users []domain.UserWithRole
	for rows.Next() {
		var user domain.UserWithRole
		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Password,
			&user.Name,
			&user.RoleID,
			&user.RoleName,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования пользователя: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при итерации по пользователям: %w", err)
	}

	return users, nil
}

func (r *userRepository) CountUsers(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM users`

	var count int
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("ошибка подсчета пользователей: %w", err)
	}

	return count, nil
}

func (r *userRepository) GetUsersByRoles(ctx context.Context, roles []string, limit, offset int) ([]domain.UserWithRole, error) {
	query := `
		SELECT 
			u.id, u.email, u.password, u.name, u.role_id,
			r.name as role_name, u.created_at, u.updated_at
		FROM users u
		JOIN roles r ON u.role_id = r.id
		WHERE r.name = ANY($1::text[])
		ORDER BY u.id
		LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, query, roles, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("РѕС€РёР±РєР° РїСЂРё РїРѕР»СѓС‡РµРЅРёРё СЃРїРёСЃРєР° РїРѕР»СЊР·РѕРІР°С‚РµР»РµР№ РїРѕ СЂРѕР»СЏРј: %w", err)
	}
	defer rows.Close()

	var users []domain.UserWithRole
	for rows.Next() {
		var user domain.UserWithRole
		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Password,
			&user.Name,
			&user.RoleID,
			&user.RoleName,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("РѕС€РёР±РєР° СЃРєР°РЅРёСЂРѕРІР°РЅРёСЏ РїРѕР»СЊР·РѕРІР°С‚РµР»СЏ: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("РѕС€РёР±РєР° РїСЂРё РёС‚РµСЂР°С†РёРё РїРѕ РїРѕР»СЊР·РѕРІР°С‚РµР»СЏРј: %w", err)
	}

	return users, nil
}

func (r *userRepository) CountUsersByRoles(ctx context.Context, roles []string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM users u
		JOIN roles r ON u.role_id = r.id
		WHERE r.name = ANY($1::text[])
	`

	var count int
	err := r.pool.QueryRow(ctx, query, roles).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("РѕС€РёР±РєР° РїРѕРґСЃС‡РµС‚Р° РїРѕР»СЊР·РѕРІР°С‚РµР»РµР№ РїРѕ СЂРѕР»СЏРј: %w", err)
	}

	return count, nil
}
