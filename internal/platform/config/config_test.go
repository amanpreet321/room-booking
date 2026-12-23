package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestLoadUsesDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"DATABASE_URL": "postgres://localhost/rooms"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Address != ":8080" || c.LogLevel != slog.LevelInfo || c.MaxDBConns != 10 || c.RequestTimeout != 10*time.Second {
		t.Fatalf("incorrect defaults: %+v", c)
	}
}

func TestLoadReportsAllProblemsTogether(t *testing.T) {
	_, err := Load(env(map[string]string{
		"PORT": "99999", "LOG_LEVEL": "loud", "DB_MAX_CONNS": "many", "REQUEST_TIMEOUT": "-1s",
	}))
	if err == nil {
		t.Fatal("got no error")
	}
	for _, name := range []string{"DATABASE_URL", "PORT", "LOG_LEVEL", "DB_MAX_CONNS", "REQUEST_TIMEOUT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("the error does not name %s: %v", name, err)
		}
	}
}
