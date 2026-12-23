package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/amanpreet321/room-booking/internal/platform/logging"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func send(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return w
}

func TestRoutes(t *testing.T) {
	down := errors.New("connection refused to 10.0.0.1")
	for _, c := range []struct {
		name, path string
		dbErr      error
		status     int
		contains   string
	}{
		{"health does not need the database", "/healthz", down, 200, `"ok"`},
		{"ready", "/readyz", nil, 200, `"ready"`},
		{"not ready without the database", "/readyz", down, 503, "NOT_READY"},
		{"unknown API address", "/api/nothing", nil, 404, "NOT_FOUND"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := send(t, NewHandler(slog.New(slog.DiscardHandler), fakeDB{c.dbErr}, time.Second), c.path)
			if w.Code != c.status || !strings.Contains(w.Body.String(), c.contains) {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
			if strings.Contains(w.Body.String(), "10.0.0.1") {
				t.Fatal("the answer shows an internal address")
			}
		})
	}
}

func TestRequestIDIsInTheAnswerAndTheLog(t *testing.T) {
	var logs bytes.Buffer
	h := NewHandler(logging.New(&logs, slog.LevelInfo), fakeDB{}, time.Second)
	w := send(t, h, "/api/nothing?email=person@example.com")
	id := w.Header().Get("X-Request-Id")
	var body errorBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	if id == "" || body.Error.RequestID != id || record["requestId"] != id {
		t.Fatalf("different IDs: header %q, body %q, log %q", id, body.Error.RequestID, record["requestId"])
	}
	if strings.Contains(logs.String(), "person@example.com") {
		t.Fatal("the log shows the query")
	}
}

func TestPanicBecomesAnError(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	h := withRecover(log, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret detail") }))
	w := send(t, h, "/")
	if w.Code != 500 || strings.Contains(w.Body.String(), "secret detail") {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestRunLetsAnOpenRequestFinish(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})
	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- Run(ctx, slog.New(slog.DiscardHandler), listener, h, 5*time.Second) }()

	status := make(chan int, 1)
	go func() {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+listener.Addr().String(), nil)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			status <- 0
			return
		}
		_ = res.Body.Close()
		status <- res.StatusCode
	}()
	<-started
	stop()
	time.Sleep(50 * time.Millisecond)
	close(release)
	if got := <-status; got != http.StatusNoContent {
		t.Fatalf("the open request got %d", got)
	}
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
}
