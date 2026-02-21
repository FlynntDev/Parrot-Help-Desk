package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/domain"
)

type serviceRepoMock struct {
	users    map[int]*domain.UserWithRole
	settings map[int]*domain.UserSettings
}

func cloneSettings(settings *domain.UserSettings) *domain.UserSettings {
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

func (m *serviceRepoMock) GetUserByEmail(_ context.Context, email string) (*domain.UserWithRole, error) {
	for _, user := range m.users {
		if user != nil && user.Email == email {
			cloned := *user
			return &cloned, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *serviceRepoMock) GetUserByID(_ context.Context, id int) (*domain.UserWithRole, error) {
	user, ok := m.users[id]
	if !ok || user == nil {
		return nil, errors.New("not found")
	}
	cloned := *user
	return &cloned, nil
}

func (m *serviceRepoMock) GetUserSettings(_ context.Context, userID int) (*domain.UserSettings, error) {
	settings, ok := m.settings[userID]
	if !ok || settings == nil {
		return nil, nil
	}
	return cloneSettings(settings), nil
}

func (m *serviceRepoMock) UpsertUserSettings(_ context.Context, settings *domain.UserSettings) error {
	if settings == nil {
		return errors.New("settings is nil")
	}

	if m.settings == nil {
		m.settings = make(map[int]*domain.UserSettings)
	}

	now := time.Now().UTC()
	existing := cloneSettings(m.settings[settings.UserID])
	next := cloneSettings(settings)
	if existing != nil && existing.CreatedAt != nil {
		next.CreatedAt = existing.CreatedAt
	} else {
		next.CreatedAt = &now
	}
	next.UpdatedAt = &now

	m.settings[settings.UserID] = next
	return nil
}

func (m *serviceRepoMock) CreateUser(_ context.Context, _ *domain.User) error {
	return nil
}

func (m *serviceRepoMock) UpdateUser(_ context.Context, _ *domain.User) error {
	return nil
}

func (m *serviceRepoMock) DeleteUser(_ context.Context, _ int) error {
	return nil
}

func (m *serviceRepoMock) GetUsers(_ context.Context, _, _ int) ([]domain.UserWithRole, error) {
	return []domain.UserWithRole{}, nil
}

func (m *serviceRepoMock) CountUsers(_ context.Context) (int, error) {
	return len(m.users), nil
}

func (m *serviceRepoMock) GetUsersByRoles(_ context.Context, _ []string, _, _ int) ([]domain.UserWithRole, error) {
	return []domain.UserWithRole{}, nil
}

func (m *serviceRepoMock) CountUsersByRoles(_ context.Context, _ []string) (int, error) {
	return 0, nil
}

func strPtr(value string) *string {
	return &value
}

func intPtr(value int) *int {
	return &value
}

func TestGetMeSettings_ReturnsDefaultsWhenSettingsMissing(t *testing.T) {
	repo := &serviceRepoMock{
		users: map[int]*domain.UserWithRole{
			1: {User: domain.User{ID: 1}},
		},
		settings: map[int]*domain.UserSettings{},
	}

	svc := NewUserService(repo)
	settings, err := svc.GetMeSettings(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetMeSettings returned error: %v", err)
	}

	if settings.DefaultScope != domain.UserSettingsDefaultScope {
		t.Fatalf("expected default scope %q, got %q", domain.UserSettingsDefaultScope, settings.DefaultScope)
	}
	if settings.DefaultSortBy != domain.UserSettingsDefaultSortBy {
		t.Fatalf("expected default sort %q, got %q", domain.UserSettingsDefaultSortBy, settings.DefaultSortBy)
	}
	if settings.PageSize != domain.UserSettingsDefaultPageSize {
		t.Fatalf("expected default page size %d, got %d", domain.UserSettingsDefaultPageSize, settings.PageSize)
	}
	if settings.AutoRefreshSec != domain.UserSettingsDefaultAutoRefreshSec {
		t.Fatalf("expected default auto refresh %d, got %d", domain.UserSettingsDefaultAutoRefreshSec, settings.AutoRefreshSec)
	}
	if settings.InterfaceLang != domain.UserSettingsDefaultLanguage {
		t.Fatalf("expected default language %q, got %q", domain.UserSettingsDefaultLanguage, settings.InterfaceLang)
	}
}

func TestUpdateMeSettings_UpdatesSettings(t *testing.T) {
	repo := &serviceRepoMock{
		users: map[int]*domain.UserWithRole{
			7: {User: domain.User{ID: 7}},
		},
		settings: map[int]*domain.UserSettings{},
	}

	svc := NewUserService(repo)
	updated, err := svc.UpdateMeSettings(context.Background(), 7, domain.UpdateMeSettingsRequest{
		DefaultScope:   strPtr(domain.UserSettingsScopeAssigned),
		DefaultSortBy:  strPtr(domain.UserSettingsSortCreatedAt),
		PageSize:       intPtr(20),
		AutoRefreshSec: intPtr(60),
		InterfaceLang:  strPtr(domain.UserSettingsLanguageEN),
	})
	if err != nil {
		t.Fatalf("UpdateMeSettings returned error: %v", err)
	}

	if updated.DefaultScope != domain.UserSettingsScopeAssigned {
		t.Fatalf("expected scope %q, got %q", domain.UserSettingsScopeAssigned, updated.DefaultScope)
	}
	if updated.DefaultSortBy != domain.UserSettingsSortCreatedAt {
		t.Fatalf("expected sort %q, got %q", domain.UserSettingsSortCreatedAt, updated.DefaultSortBy)
	}
	if updated.PageSize != 20 {
		t.Fatalf("expected page_size=20, got %d", updated.PageSize)
	}
	if updated.AutoRefreshSec != 60 {
		t.Fatalf("expected auto_refresh_sec=60, got %d", updated.AutoRefreshSec)
	}
	if updated.InterfaceLang != domain.UserSettingsLanguageEN {
		t.Fatalf("expected interface_language=%s, got %q", domain.UserSettingsLanguageEN, updated.InterfaceLang)
	}
	if updated.CreatedAt == nil || updated.UpdatedAt == nil {
		t.Fatalf("expected created_at and updated_at to be set")
	}
}

func TestUpdateMeSettings_InvalidValuesReturnError(t *testing.T) {
	tests := []struct {
		name string
		req  domain.UpdateMeSettingsRequest
	}{
		{
			name: "invalid scope",
			req: domain.UpdateMeSettingsRequest{
				DefaultScope: strPtr("invalid"),
			},
		},
		{
			name: "invalid sort",
			req: domain.UpdateMeSettingsRequest{
				DefaultSortBy: strPtr("invalid"),
			},
		},
		{
			name: "invalid page size",
			req: domain.UpdateMeSettingsRequest{
				PageSize: intPtr(99),
			},
		},
		{
			name: "invalid auto refresh",
			req: domain.UpdateMeSettingsRequest{
				AutoRefreshSec: intPtr(7),
			},
		},
		{
			name: "invalid language",
			req: domain.UpdateMeSettingsRequest{
				InterfaceLang: strPtr("de"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &serviceRepoMock{
				users: map[int]*domain.UserWithRole{
					3: {User: domain.User{ID: 3}},
				},
				settings: map[int]*domain.UserSettings{},
			}
			svc := NewUserService(repo)

			_, err := svc.UpdateMeSettings(context.Background(), 3, tt.req)
			if !errors.Is(err, ErrInvalidUserSettings) {
				t.Fatalf("expected ErrInvalidUserSettings, got %v", err)
			}
		})
	}
}
