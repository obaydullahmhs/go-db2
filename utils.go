package godb2

import (
	"fmt"
	"strings"
)

// ValidateDSN validates a connection string and returns helpful error messages.
func ValidateDSN(dsn string) error {
	if strings.TrimSpace(dsn) == "" {
		return fmt.Errorf("DSN cannot be empty")
	}

	cfg, err := parseDSN(dsn)
	if err != nil {
		return fmt.Errorf("invalid DSN: %w", err)
	}

	// Check required fields
	if cfg.Hostname == "" {
		return fmt.Errorf("hostname is required in DSN")
	}
	if cfg.Database == "" {
		return fmt.Errorf("database is required in DSN")
	}
	if cfg.Username == "" {
		return fmt.Errorf("username is required in DSN")
	}

	// Validate port range
	if cfg.Port < 1 || cfg.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", cfg.Port)
	}

	return nil
}

// FormatDSN creates a DSN string from individual components.
func FormatDSN(hostname, database, username, password string, port int) string {
	parts := []string{
		fmt.Sprintf("hostname=%s", hostname),
		fmt.Sprintf("port=%d", port),
		fmt.Sprintf("database=%s", database),
		fmt.Sprintf("uid=%s", username),
	}

	if password != "" {
		parts = append(parts, fmt.Sprintf("pwd=%s", password))
	}

	return strings.Join(parts, ";")
}

// ParseDSN is a public wrapper around parseDSN for external use.
func ParseDSN(dsn string) (hostname, database, username, password string, port int, err error) {
	cfg, err := parseDSN(dsn)
	if err != nil {
		return "", "", "", "", 0, err
	}

	return cfg.Hostname, cfg.Database, cfg.Username, cfg.Password, cfg.Port, nil
}
