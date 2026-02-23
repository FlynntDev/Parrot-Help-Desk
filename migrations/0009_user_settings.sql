-- +goose Up
CREATE TABLE user_settings (
    user_id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    default_scope TEXT NOT NULL DEFAULT 'all',
    default_sort_by TEXT NOT NULL DEFAULT 'updated_at',
    page_size INT NOT NULL DEFAULT 10,
    auto_refresh_sec INT NOT NULL DEFAULT 30,
    interface_language TEXT NOT NULL DEFAULT 'ru',
    timezone TEXT NOT NULL DEFAULT 'UTC',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_user_settings_default_scope
        CHECK (default_scope IN ('all', 'my', 'assigned', 'open', 'closed', 'overdue')),
    CONSTRAINT chk_user_settings_default_sort_by
        CHECK (default_sort_by IN ('updated_at', 'created_at')),
    CONSTRAINT chk_user_settings_page_size
        CHECK (page_size IN (10, 20, 50)),
    CONSTRAINT chk_user_settings_auto_refresh_sec
        CHECK (auto_refresh_sec IN (0, 15, 30, 60, 120)),
    CONSTRAINT chk_user_settings_interface_language
        CHECK (interface_language IN ('ru', 'en'))
);

-- +goose Down
DROP TABLE user_settings;
