package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const settingLookupAutoEnabled = "lookup_auto_enabled"

// SettingsService stores application preferences in the app_settings table.
type SettingsService struct {
	db *sql.DB
}

func NewSettingsService(db *sql.DB) *SettingsService {
	return &SettingsService{db: db}
}

// GetLookupAutoEnabled reports whether automatic selection lookup is enabled.
// It defaults to false when the setting has not been saved.
func (s *SettingsService) GetLookupAutoEnabled() (bool, error) {
	var value string
	err := s.db.QueryRow(
		`SELECT value FROM app_settings WHERE key = ?`,
		settingLookupAutoEnabled,
	).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("get lookup auto setting: %w", err)
	}
	value = strings.TrimSpace(value)
	return value == "1" || strings.EqualFold(value, "true"), nil
}

// SetLookupAutoEnabled persists whether automatic selection lookup is enabled.
func (s *SettingsService) SetLookupAutoEnabled(enabled bool) error {
	value := "0"
	if enabled {
		value = "1"
	}
	if _, err := s.db.Exec(
		`INSERT INTO app_settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		settingLookupAutoEnabled, value,
	); err != nil {
		return fmt.Errorf("set lookup auto setting: %w", err)
	}
	return nil
}
