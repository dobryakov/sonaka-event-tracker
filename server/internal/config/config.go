package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const defaultMaxPayload = 8192

// Config holds runtime configuration loaded from the environment.
type Config struct {
	MySQLDSN string
	UDPListenAddr       string
	MaxPayloadBytes     int
	MigrationsDir string
}

// Load reads configuration from environment variables.
// MySQL: DATABASE_URL (mysql://user:pass@tcp(host:port)/dbname?params) or
// MYSQL_USER, MYSQL_PASSWORD, MYSQL_HOST, MYSQL_PORT, MYSQL_DATABASE.
// UDP: EVENT_UDP_ADDR (e.g. :9000 or 0.0.0.0:9000) or EVENT_UDP_HOST + EVENT_UDP_PORT.
// EVENT_UDP_MAX_PAYLOAD_BYTES defaults to 8192.
// MIGRATIONS_PATH defaults to "migrations" (relative to working directory).
func Load() (Config, error) {
	var c Config
	max := defaultMaxPayload
	if v := strings.TrimSpace(os.Getenv("EVENT_UDP_MAX_PAYLOAD_BYTES")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("EVENT_UDP_MAX_PAYLOAD_BYTES must be a positive integer")
		}
		max = n
	}
	c.MaxPayloadBytes = max

	addr := strings.TrimSpace(os.Getenv("EVENT_UDP_ADDR"))
	if addr == "" {
		host := strings.TrimSpace(os.Getenv("EVENT_UDP_HOST"))
		port := strings.TrimSpace(os.Getenv("EVENT_UDP_PORT"))
		if host != "" && port != "" {
			addr = host + ":" + port
		}
	}
	if addr == "" {
		addr = ":9000"
	}
	c.UDPListenAddr = addr

	dsn, err := mysqlDSNFromEnv()
	if err != nil {
		return Config{}, err
	}
	c.MySQLDSN = dsn

	c.MigrationsDir = strings.TrimSpace(os.Getenv("MIGRATIONS_PATH"))
	if c.MigrationsDir == "" {
		c.MigrationsDir = "migrations"
	}

	return c, nil
}

func mysqlDSNFromEnv() (string, error) {
	if u := strings.TrimSpace(os.Getenv("DATABASE_URL")); u != "" {
		parsed, err := url.Parse(u)
		if err != nil {
			return "", fmt.Errorf("DATABASE_URL: %w", err)
		}
		if parsed.Scheme != "mysql" {
			return "", fmt.Errorf("DATABASE_URL scheme must be mysql")
		}
		user := parsed.User.Username()
		pass, _ := parsed.User.Password()
		host := parsed.Hostname()
		if host == "" {
			return "", fmt.Errorf("DATABASE_URL missing host")
		}
		port := parsed.Port()
		if port == "" {
			port = "3306"
		}
		db := strings.TrimPrefix(parsed.EscapedPath(), "/")
		if db == "" {
			return "", fmt.Errorf("DATABASE_URL missing database name")
		}
		q := parsed.Query()
		q.Set("parseTime", "true")
		q.Set("multiStatements", "true")
		enc := q.Encode()
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", user, pass, host, port, db, enc), nil
	}

	user := strings.TrimSpace(os.Getenv("MYSQL_USER"))
	pass := os.Getenv("MYSQL_PASSWORD")
	host := strings.TrimSpace(os.Getenv("MYSQL_HOST"))
	port := strings.TrimSpace(os.Getenv("MYSQL_PORT"))
	db := strings.TrimSpace(os.Getenv("MYSQL_DATABASE"))
	if user == "" || host == "" || db == "" {
		return "", fmt.Errorf("set DATABASE_URL or MYSQL_USER, MYSQL_HOST, MYSQL_DATABASE (and MYSQL_PASSWORD, MYSQL_PORT if needed)")
	}
	if port == "" {
		port = "3306"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true", user, pass, host, port, db), nil
}

// MigrateDatabaseURL returns a URL suitable for golang-migrate mysql driver.
func (c Config) MigrateDatabaseURL() (string, error) {
	q := url.Values{}
	q.Set("multiStatements", "true")
	if raw := strings.TrimSpace(os.Getenv("DATABASE_URL")); raw != "" {
		parsed, err := url.Parse(raw)
		if err != nil {
			return "", err
		}
		user := parsed.User.Username()
		pass, _ := parsed.User.Password()
		host := parsed.Hostname()
		if host == "" {
			return "", fmt.Errorf("DATABASE_URL missing host")
		}
		port := parsed.Port()
		if port == "" {
			port = "3306"
		}
		db := strings.TrimPrefix(parsed.EscapedPath(), "/")
		if db == "" {
			return "", fmt.Errorf("DATABASE_URL missing database name")
		}
		auth := url.UserPassword(user, pass)
		return fmt.Sprintf("mysql://%s@tcp(%s:%s)/%s?%s", auth.String(), host, port, db, q.Encode()), nil
	}
	user := strings.TrimSpace(os.Getenv("MYSQL_USER"))
	pass := os.Getenv("MYSQL_PASSWORD")
	host := strings.TrimSpace(os.Getenv("MYSQL_HOST"))
	port := strings.TrimSpace(os.Getenv("MYSQL_PORT"))
	db := strings.TrimSpace(os.Getenv("MYSQL_DATABASE"))
	if user == "" || host == "" || db == "" {
		return "", fmt.Errorf("set DATABASE_URL or MYSQL_* for migrations")
	}
	if port == "" {
		port = "3306"
	}
	auth := url.UserPassword(user, pass)
	return fmt.Sprintf("mysql://%s@tcp(%s:%s)/%s?%s", auth.String(), host, port, db, q.Encode()), nil
}
