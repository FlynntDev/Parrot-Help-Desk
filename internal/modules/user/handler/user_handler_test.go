package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	authMiddleware "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/middleware"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/service"
)

type handlerRepoMock struct {
	users    map[int]*domain.UserWithRole
	settings map[int]*domain.UserSettings
}

func cloneHandlerSettings(settings *domain.UserSettings) *domain.UserSettings {
	if settings == nil {
		return nil
	}

	cloned := *settings
	if settings.CreatedAt != nil {
		created := *settings.CreatedAt
		cloned.CreatedAt = &created
	}
	if settings.UpdatedAt != nil {
		updated := *settings.UpdatedAt
		cloned.UpdatedAt = &updated
	}
	return &cloned
}

func (m *handlerRepoMock) GetUserByEmail(_ context.Context, email string) (*domain.UserWithRole, error) {
	for _, user := range m.users {
		if user != nil && user.Email == email {
			cloned := *user
			return &cloned, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *handlerRepoMock) GetUserByID(_ context.Context, id int) (*domain.UserWithRole, error) {
	user, ok := m.users[id]
	if !ok || user == nil {
		return nil, errors.New("not found")
	}
	cloned := *user
	return &cloned, nil
}

func (m *handlerRepoMock) GetUserSettings(_ context.Context, userID int) (*domain.UserSettings, error) {
	settings, ok := m.settings[userID]
	if !ok || settings == nil {
		return nil, nil
	}
	return cloneHandlerSettings(settings), nil
}

func (m *handlerRepoMock) UpsertUserSettings(_ context.Context, settings *domain.UserSettings) error {
	if settings == nil {
		return errors.New("settings is nil")
	}
	if m.settings == nil {
		m.settings = make(map[int]*domain.UserSettings)
	}

	now := time.Now().UTC()
	existing := cloneHandlerSettings(m.settings[settings.UserID])
	next := cloneHandlerSettings(settings)
	if existing != nil && existing.CreatedAt != nil {
		next.CreatedAt = existing.CreatedAt
	} else {
		next.CreatedAt = &now
	}
	next.UpdatedAt = &now
	m.settings[settings.UserID] = next
	return nil
}

func (m *handlerRepoMock) CreateUser(_ context.Context, _ *domain.User) error {
	return nil
}

func (m *handlerRepoMock) UpdateUser(_ context.Context, _ *domain.User) error {
	return nil
}

func (m *handlerRepoMock) DeleteUser(_ context.Context, _ int) error {
	return nil
}

func (m *handlerRepoMock) GetUsers(_ context.Context, _, _ int) ([]domain.UserWithRole, error) {
	return []domain.UserWithRole{}, nil
}

func (m *handlerRepoMock) CountUsers(_ context.Context) (int, error) {
	return len(m.users), nil
}

func (m *handlerRepoMock) GetUsersByRoles(_ context.Context, _ []string, _, _ int) ([]domain.UserWithRole, error) {
	return []domain.UserWithRole{}, nil
}

func (m *handlerRepoMock) CountUsersByRoles(_ context.Context, _ []string) (int, error) {
	return 0, nil
}

func withUser(req *http.Request, id int, role string) *http.Request {
	ctx := authMiddleware.WithUser(req.Context(), &authDomain.UserContext{
		ID:   id,
		Role: role,
	})
	return req.WithContext(ctx)
}

func TestGetMeSettings_Unauthorized(t *testing.T) {
	repo := &handlerRepoMock{}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users/me/settings", nil)
	rr := httptest.NewRecorder()

	h.GetMeSettings(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rr.Code)
	}
}

func TestGetMeSettings_ReturnsDefaultsWhenMissing(t *testing.T) {
	repo := &handlerRepoMock{
		users: map[int]*domain.UserWithRole{
			10: {User: domain.User{ID: 10, Email: "user@example.com"}},
		},
		settings: map[int]*domain.UserSettings{},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users/me/settings", nil)
	req = withUser(req, 10, authDomain.RoleUser)
	rr := httptest.NewRecorder()

	h.GetMeSettings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp domain.UserSettings
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response body: %v", err)
	}

	if resp.DefaultScope != domain.UserSettingsDefaultScope {
		t.Fatalf("expected default scope %q, got %q", domain.UserSettingsDefaultScope, resp.DefaultScope)
	}
	if resp.DefaultSortBy != domain.UserSettingsDefaultSortBy {
		t.Fatalf("expected default sort %q, got %q", domain.UserSettingsDefaultSortBy, resp.DefaultSortBy)
	}
}

func TestPatchMeSettings_ReturnsUpdatedSettings(t *testing.T) {
	repo := &handlerRepoMock{
		users: map[int]*domain.UserWithRole{
			12: {User: domain.User{ID: 12, Email: "user12@example.com"}},
		},
		settings: map[int]*domain.UserSettings{},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := map[string]any{
		"default_scope":      "assigned",
		"default_sort_by":    "created_at",
		"page_size":          20,
		"auto_refresh_sec":   60,
		"interface_language": "en",
	}
	rawBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPatch, "/users/me/settings", bytes.NewReader(rawBody))
	req = withUser(req, 12, authDomain.RoleUser)
	rr := httptest.NewRecorder()

	h.PatchMeSettings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp domain.UserSettings
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response body: %v", err)
	}

	if resp.DefaultScope != "assigned" {
		t.Fatalf("expected default_scope=assigned, got %q", resp.DefaultScope)
	}
	if resp.DefaultSortBy != "created_at" {
		t.Fatalf("expected default_sort_by=created_at, got %q", resp.DefaultSortBy)
	}
	if resp.PageSize != 20 {
		t.Fatalf("expected page_size=20, got %d", resp.PageSize)
	}
	if resp.AutoRefreshSec != 60 {
		t.Fatalf("expected auto_refresh_sec=60, got %d", resp.AutoRefreshSec)
	}
	if resp.InterfaceLang != "en" {
		t.Fatalf("expected interface_language=en, got %q", resp.InterfaceLang)
	}
}
