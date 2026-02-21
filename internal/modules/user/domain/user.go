package domain

import (
	"time"
)

type User struct {
	ID        int       `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"-" db:"password"`
	Name      string    `json:"name" db:"name"`
	RoleID    int       `json:"role_id" db:"role_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type UserWithRole struct {
	User
	RoleName string `json:"role" db:"role_name"`
}

type CreateUserRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Name     string `json:"name" validate:"required,min=2"`
	RoleID   int    `json:"role_id" validate:"required,min=1"`
}

type UpdateUserRequest struct {
	Email  *string `json:"email" validate:"omitempty,email"`
	Name   *string `json:"name" validate:"omitempty,min=2"`
	RoleID *int    `json:"role_id" validate:"omitempty,min=1"`
}

const (
	UserSettingsScopeAll      = "all"
	UserSettingsScopeMy       = "my"
	UserSettingsScopeAssigned = "assigned"
	UserSettingsScopeOpen     = "open"
	UserSettingsScopeClosed   = "closed"
	UserSettingsScopeOverdue  = "overdue"

	UserSettingsSortUpdatedAt = "updated_at"
	UserSettingsSortCreatedAt = "created_at"

	UserSettingsLanguageRU = "ru"
	UserSettingsLanguageEN = "en"

	UserSettingsDefaultScope          = UserSettingsScopeAll
	UserSettingsDefaultSortBy         = UserSettingsSortUpdatedAt
	UserSettingsDefaultPageSize       = 10
	UserSettingsDefaultAutoRefreshSec = 30
	UserSettingsDefaultLanguage       = UserSettingsLanguageRU
)

type UserSettings struct {
	UserID         int        `json:"user_id" db:"user_id"`
	DefaultScope   string     `json:"default_scope" db:"default_scope"`
	DefaultSortBy  string     `json:"default_sort_by" db:"default_sort_by"`
	PageSize       int        `json:"page_size" db:"page_size"`
	AutoRefreshSec int        `json:"auto_refresh_sec" db:"auto_refresh_sec"`
	InterfaceLang  string     `json:"interface_language" db:"interface_language"`
	CreatedAt      *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

type UpdateMeSettingsRequest struct {
	DefaultScope   *string `json:"default_scope"`
	DefaultSortBy  *string `json:"default_sort_by"`
	PageSize       *int    `json:"page_size"`
	AutoRefreshSec *int    `json:"auto_refresh_sec"`
	InterfaceLang  *string `json:"interface_language"`
}
