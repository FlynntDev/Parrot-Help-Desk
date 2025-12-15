package service

import (
	"context"
	"errors"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidRole       = errors.New("invalid role")
)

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

	if req.Password != nil {
		hashed, err := bcrypt.GenerateFromPassword(
			[]byte(*req.Password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashed)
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

// ValidateCredentials проверяет учетные данные пользователя
func (s *UserService) ValidateCredentials(ctx context.Context, email, password string) (*domain.UserWithRole, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidPassword
	}

	return user, nil
}
