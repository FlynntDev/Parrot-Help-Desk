package service

import (
	"context"
	"errors"
	"time"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	userRepo "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type AuthService struct {
	users      userRepo.UserRepository
	jwtSecret  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewAuthService(
	users userRepo.UserRepository,
	jwtSecret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) *AuthService {

	if jwtSecret == "" {
		panic("jwt secret must not be empty")
	}

	if accessTTL <= 0 || refreshTTL <= 0 {
		panic("invalid token TTL")
	}

	return &AuthService{
		users:      users,
		jwtSecret:  []byte(jwtSecret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (s *AuthService) Login(
	ctx context.Context,
	req authDomain.LoginRequest,
) (*authDomain.LoginResponse, error) {

	user, err := s.users.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, accessExp, err := s.generateAccessToken(
		user.ID,
		user.RoleName,
	)
	if err != nil {
		return nil, err
	}

	refreshToken, refreshExp, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &authDomain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		AccessExp:    accessExp,
		RefreshExp:   refreshExp,
	}, nil
}

func (s *AuthService) generateAccessToken(userID int, role string) (string, time.Time, error) {
	expiresAt := time.Now().Add(s.accessTTL)

	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"exp":  expiresAt.Unix(),
		"iat":  time.Now().Unix(),
		"typ":  "access",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(s.jwtSecret)
	return signed, expiresAt, err
}

func (s *AuthService) generateRefreshToken(userID int) (string, time.Time, error) {
	expiresAt := time.Now().Add(s.refreshTTL)

	claims := jwt.MapClaims{
		"sub": userID,
		"exp": expiresAt.Unix(),
		"iat": time.Now().Unix(),
		"typ": "refresh",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(s.jwtSecret)
	return signed, expiresAt, err
}
