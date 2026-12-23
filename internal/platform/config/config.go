// Package config reads the settings from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"
)

// Config holds all settings of the Go program.
type Config struct {
	DatabaseURL            string
	Address                string
	LogLevel               slog.Level
	MaxDBConns             int32
	RequestTimeout         time.Duration
	ShutdownTimeout        time.Duration
	SessionLifetime        time.Duration
	SessionCookieSecure    bool
	AuthAccountMaxAttempts int
	AuthIPMaxAttempts      int
	AuthAttemptWindow      time.Duration
	AuthBlockDuration      time.Duration
}

// Load reads the settings with getenv, and reports all incorrect values together.
func Load(getenv func(string) string) (Config, error) {
	r := reader{getenv: getenv}
	c := Config{
		DatabaseURL:            r.required("DATABASE_URL"),
		Address:                net.JoinHostPort(r.text("HOST", ""), strconv.Itoa(r.number("PORT", 8080, 65535))),
		LogLevel:               r.level("LOG_LEVEL", slog.LevelInfo),
		MaxDBConns:             int32(r.number("DB_MAX_CONNS", 10, 100)), //nolint:gosec // the range is 1 to 100
		RequestTimeout:         r.duration("REQUEST_TIMEOUT", 10*time.Second),
		ShutdownTimeout:        r.duration("SHUTDOWN_TIMEOUT", 15*time.Second),
		SessionLifetime:        r.duration("SESSION_LIFETIME", 12*time.Hour),
		SessionCookieSecure:    r.boolean("SESSION_COOKIE_SECURE", true),
		AuthAccountMaxAttempts: r.number("AUTH_ACCOUNT_MAX_ATTEMPTS", 5, 1000),
		AuthIPMaxAttempts:      r.number("AUTH_IP_MAX_ATTEMPTS", 50, 10000),
		AuthAttemptWindow:      r.duration("AUTH_ATTEMPT_WINDOW", 15*time.Minute),
		AuthBlockDuration:      r.duration("AUTH_BLOCK_DURATION", 15*time.Minute),
	}
	return c, errors.Join(r.errs...)
}

type reader struct {
	getenv func(string) string
	errs   []error
}

func (r *reader) fail(name, problem string) {
	r.errs = append(r.errs, fmt.Errorf("%s: %s", name, problem))
}

func (r *reader) text(name, fallback string) string {
	if v := r.getenv(name); v != "" {
		return v
	}
	return fallback
}

func (r *reader) required(name string) string {
	v := r.getenv(name)
	if v == "" {
		r.fail(name, "is required")
	}
	return v
}

func (r *reader) number(name string, fallback, highest int) int {
	v := r.getenv(name)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > highest {
		r.fail(name, fmt.Sprintf("must be a number from 1 to %d", highest))
		return fallback
	}
	return n
}

func (r *reader) duration(name string, fallback time.Duration) time.Duration {
	v := r.getenv(name)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		r.fail(name, `must be a time such as "10s"`)
		return fallback
	}
	return d
}

func (r *reader) level(name string, fallback slog.Level) slog.Level {
	v := r.getenv(name)
	if v == "" {
		return fallback
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(v)); err != nil {
		r.fail(name, "must be debug, info, warn or error")
		return fallback
	}
	return level
}

func (r *reader) boolean(name string, fallback bool) bool {
	v := r.getenv(name)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		r.fail(name, "must be true or false")
		return fallback
	}
	return b
}
