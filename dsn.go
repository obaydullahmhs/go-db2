package godb2

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Config holds the configuration for a DB2 connection.
type Config struct {
	Hostname string
	Port     int
	Database string
	Username string
	Password string
	Timeout  time.Duration
	SSL      bool
	// Additional options can be added here
}

// parseDSN parses a connection string into a Config.
// Format: hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password
func parseDSN(dsn string) (*Config, error) {
	cfg := &Config{
		Port:    50000, // Default DB2 port
		Timeout: 30 * time.Second,
		SSL:     false,
	}

	pairs := strings.Split(dsn, ";")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}

		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("invalid DSN format: %s", pair)
		}

		key := strings.ToLower(strings.TrimSpace(kv[0]))
		value := strings.TrimSpace(kv[1])

		switch key {
		case "hostname", "host":
			cfg.Hostname = value
		case "port":
			port, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("invalid port: %s", value)
			}
			cfg.Port = port
		case "database", "db":
			cfg.Database = value
		case "uid", "username", "user":
			cfg.Username = value
		case "pwd", "password":
			cfg.Password = value
		case "timeout":
			timeout, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("invalid timeout: %s", value)
			}
			cfg.Timeout = time.Duration(timeout) * time.Second
		case "ssl":
			cfg.SSL = strings.ToLower(value) == "true" || value == "1"
		default:
			// Ignore unknown options for forward compatibility
		}
	}

	// Validate required fields
	if cfg.Hostname == "" {
		return nil, fmt.Errorf("hostname is required")
	}
	if cfg.Database == "" {
		return nil, fmt.Errorf("database is required")
	}
	if cfg.Username == "" {
		return nil, fmt.Errorf("username is required")
	}

	return cfg, nil
}
