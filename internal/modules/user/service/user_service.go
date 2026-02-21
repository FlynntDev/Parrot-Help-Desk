package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidPassword     = errors.New("invalid password")
	ErrUserAlreadyExists   = errors.New("user already exists")
	ErrInvalidRole         = errors.New("invalid role")
	ErrInvalidUserSettings = errors.New("invalid user settings")
)

var allowedSettingsScopes = map[string]struct{}{
	domain.UserSettingsScopeAll:      {},
	domain.UserSettingsScopeMy:       {},
	domain.UserSettingsScopeAssigned: {},
	domain.UserSettingsScopeOpen:     {},
	domain.UserSettingsScopeClosed:   {},
	domain.UserSettingsScopeOverdue:  {},
}

var allowedSettingsSortBy = map[string]struct{}{
	domain.UserSettingsSortUpdatedAt: {},
	domain.UserSettingsSortCreatedAt: {},
}

var allowedSettingsPageSizes = map[int]struct{}{
	10: {},
	20: {},
	50: {},
}

var allowedSettingsAutoRefreshSec = map[int]struct{}{
	0:   {},
	15:  {},
	30:  {},
	60:  {},
	120: {},
}

var allowedSettingsInterfaceLanguages = map[string]struct{}{
	domain.UserSettingsLanguageRU: {},
	domain.UserSettingsLanguageEN: {},
}

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// CreateUser создает нового пользователя
func (s *UserService) CreateUser(ctx context.Context, req domain.CreateUserRequest) (*domain.User, error) {
	// Проверяем существование пользователя
	existing, _ := s.userRepo.GetUserByEmail(ctx, req.Email)
	if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	// Хешируем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:     req.Email,
		Password:  string(hashedPassword),
		Name:      req.Name,
		RoleID:    req.RoleID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID возвращает пользователя по ID
func (s *UserService) GetUserByID(ctx context.Context, id int) (*domain.UserWithRole, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

// GetUserByEmail возвращает пользователя по email
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*domain.UserWithRole, error) {
	return s.userRepo.GetUserByEmail(ctx, email)
}

// UpdateUser обновляет пользователя
func (s *UserService) UpdateUser(
	ctx context.Context,
	id int,
	req domain.UpdateUserRequest,
) (*domain.User, error) {

	existing, err := s.userRepo.GetUserByID(ctx, id)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user := &domain.User{
		ID:        existing.ID,
		Email:     existing.Email,
		Password:  existing.Password,
		Name:      existing.Name,
		RoleID:    existing.RoleID,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: time.Now(),
	}

	if req.Email != nil {
		user.Email = *req.Email
	}

	if req.Name != nil {
		user.Name = *req.Name
	}

	if req.RoleID != nil {
		user.RoleID = *req.RoleID
	}

	if err := s.userRepo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// DeleteUser удаляет пользователя
func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	return s.userRepo.DeleteUser(ctx, id)
}

// GetUsers возвращает список пользователей с пагинацией
func (s *UserService) GetUsers(ctx context.Context, limit, offset int) ([]domain.UserWithRole, error) {
	return s.userRepo.GetUsers(ctx, limit, offset)
}

// CountUsers возвращает общее количество пользователей
func (s *UserService) CountUsers(ctx context.Context) (int, error) {
	return s.userRepo.CountUsers(ctx)
}

func (s *UserService) GetUsersByRoles(
	ctx context.Context,
	roles []string,
	limit, offset int,
) ([]domain.UserWithRole, error) {
	return s.userRepo.GetUsersByRoles(ctx, roles, limit, offset)
}

func (s *UserService) CountUsersByRoles(ctx context.Context, roles []string) (int, error) {
	return s.userRepo.CountUsersByRoles(ctx, roles)
}

func defaultUserSettings(userID int) *domain.UserSettings {
	return &domain.UserSettings{
		UserID:         userID,
		DefaultScope:   domain.UserSettingsDefaultScope,
		DefaultSortBy:  domain.UserSettingsDefaultSortBy,
		PageSize:       domain.UserSettingsDefaultPageSize,
		AutoRefreshSec: domain.UserSettingsDefaultAutoRefreshSec,
		InterfaceLang:  domain.UserSettingsDefaultLanguage,
	}
}

func (s *UserService) GetMeSettings(ctx context.Context, userID int) (*domain.UserSettings, error) {
	_, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	settings, err := s.userRepo.GetUserSettings(ctx, userID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		return defaultUserSettings(userID), nil
	}

	return settings, nil
}

func (s *UserService) UpdateMeSettings(
	ctx context.Context,
	userID int,
	req domain.UpdateMeSettingsRequest,
) (*domain.UserSettings, error) {
	_, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	settings, err := s.userRepo.GetUserSettings(ctx, userID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		settings = defaultUserSettings(userID)
	}

	if req.DefaultScope != nil {
		scope := strings.ToLower(strings.TrimSpace(*req.DefaultScope))
		if _, ok := allowedSettingsScopes[scope]; !ok {
			return nil, ErrInvalidUserSettings
		}
		settings.DefaultScope = scope
	}

	if req.DefaultSortBy != nil {
		sortBy := strings.ToLower(strings.TrimSpace(*req.DefaultSortBy))
		if _, ok := allowedSettingsSortBy[sortBy]; !ok {
			return nil, ErrInvalidUserSettings
		}
		settings.DefaultSortBy = sortBy
	}

	if req.PageSize != nil {
		if _, ok := allowedSettingsPageSizes[*req.PageSize]; !ok {
			return nil, ErrInvalidUserSettings
		}
		settings.PageSize = *req.PageSize
	}

	if req.AutoRefreshSec != nil {
		if _, ok := allowedSettingsAutoRefreshSec[*req.AutoRefreshSec]; !ok {
			return nil, ErrInvalidUserSettings
		}
		settings.AutoRefreshSec = *req.AutoRefreshSec
	}

	if req.InterfaceLang != nil {
		lang := strings.ToLower(strings.TrimSpace(*req.InterfaceLang))
		if _, ok := allowedSettingsInterfaceLanguages[lang]; !ok {
			return nil, ErrInvalidUserSettings
		}
		settings.InterfaceLang = lang
	}

	if err := s.userRepo.UpsertUserSettings(ctx, settings); err != nil {
		return nil, err
	}

	updated, err := s.userRepo.GetUserSettings(ctx, userID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return settings, nil
	}

	return updated, nil
}
