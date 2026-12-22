package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const settingLookupShortcut = "lookup_shortcut"

// SettingsService stores application preferences in the app_settings table.
type SettingsService struct {
	db *sql.DB
}

func NewSettingsService(db *sql.DB) *SettingsService {
	return &SettingsService{db: db}
}

// GetLookupShortcut returns the configured selection-lookup accelerator, or an
// empty string when the user has not customized it.
func (s *SettingsService) GetLookupShortcut() (string, error) {
	var value string
	err := s.db.QueryRow(
		`SELECT value FROM app_settings WHERE key = ?`,
		settingLookupShortcut,
	).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get lookup shortcut: %w", err)
	}
	return strings.TrimSpace(value), nil
}

// SetLookupShortcut persists the selection-lookup accelerator.
func (s *SettingsService) SetLookupShortcut(accelerator string) error {
	accelerator = strings.TrimSpace(accelerator)
	if accelerator == "" {
		return nil
	}
	if _, err := s.db.Exec(
		`INSERT INTO app_settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		settingLookupShortcut, accelerator,
	); err != nil {
		return fmt.Errorf("set lookup shortcut: %w", err)
	}
	return nil
}
