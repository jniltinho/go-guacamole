package server

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/jniltinho/go-guacamole/internal/config"
	"github.com/jniltinho/go-guacamole/internal/store"
	"github.com/jniltinho/go-guacamole/internal/tunnel"
)

func TestCleanTranscript(t *testing.T) {
	in := "\x1b]0;lab@host: ~\x07\x1b[01;32mlab@host\x1b[00m:~$ ls\b\bls -l\r\ntotal 0\r\n\x1b[?2004hprompt$ "
	got := cleanTranscript(in)
	want := "lab@host:~$ ls -l\ntotal 0\nprompt$\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestRecordingParamsAndPolicy(t *testing.T) {
	a := &App{Cfg: &config.Config{Recording: config.RecordingConfig{Enabled: true, Path: "/record", Screen: true, Typescript: true}}}
	conn := &store.Connection{Protocol: "ssh", Parameters: map[string]string{"hostname": "h", "recording-path": "/elsewhere", "typescript-name": "x"}}
	tn := &tunnel.Tunnel{ID: "0f8fad5b-d9cb-469f-a165-70867728950e", RecVideo: true, RecText: true}
	p := a.recordingParams(conn, tn)
	if p["recording-path"] != "/record" || p["recording-name"] != tn.ID || p["typescript-name"] != tn.ID+".typescript" || p["create-recording-path"] != "true" {
		t.Fatalf("ssh params: %v", p)
	}
	if p["recording-include-keys"] != "" {
		t.Fatal("keys not requested")
	}
	if conn.Parameters["recording-path"] != "/elsewhere" {
		t.Fatal("stored connection parameters must not be mutated")
	}
	// hand-typed recording parameters never reach guacd when the policy records nothing
	if p := a.recordingParams(conn, &tunnel.Tunnel{ID: "x"}); p["recording-path"] != "" || p["typescript-name"] != "" || p["hostname"] != "h" {
		t.Fatalf("unrecorded params: %v", p)
	}
	// an exception starts the session without capture
	if p := a.recordingParams(conn, &tunnel.Tunnel{ID: "x", RecVideo: true, RecException: true}); p["recording-path"] != "" {
		t.Fatal("exception must not record")
	}
	if _, err := a.recordingFile("../../etc/passwd"); err == nil {
		t.Fatal("path traversal accepted")
	}

	on, off := "on", "off"
	d := recDefaults{Video: true, Text: true, Keys: true}
	if s := effectiveRecording(&store.Connection{Protocol: "rdp"}, d); !s.Video || s.Text || !s.Keys {
		t.Fatalf("rdp: %+v (text is SSH only)", s)
	}
	if s := effectiveRecording(&store.Connection{Protocol: "ssh", RecVideo: &off, RecKeys: &on}, d); s.Video || s.Keys || !s.Text {
		t.Fatalf("keys need video: %+v", s)
	}
	if !longer(keepForever, 30) || longer(30, keepForever) || !longer(90, 30) || longer(30, 30) {
		t.Fatal("retention ordering")
	}
}

// failingReader fails on its first read, like a remote recording whose object-storage read breaks before any byte.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("storage read failed") }

// TestRecordingStreamStatus pins Echo v5.5.0's Stream behavior relied on by recording playback: a read that fails
// before the first byte reaches the API error handler instead of committing an empty 200.
func TestRecordingStreamStatus(t *testing.T) {
	a := &App{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	e := echo.NewWithConfig(echo.Config{HTTPErrorHandler: a.errorHandler})
	for _, tc := range []struct {
		name   string
		body   io.Reader
		status int
		want   string
	}{
		{"failing reader", failingReader{}, http.StatusInternalServerError, `"INTERNAL"`},
		{"ok reader", strings.NewReader("4.size,1.0;"), http.StatusOK, "4.size,1.0;"},
	} {
		e.GET("/"+strings.ReplaceAll(tc.name, " ", "-"), func(c *echo.Context) error {
			return c.Stream(http.StatusOK, "application/octet-stream", tc.body)
		})
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+strings.ReplaceAll(tc.name, " ", "-"), nil))
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: got %d %q, want %d containing %q", tc.name, rec.Code, rec.Body.String(), tc.status, tc.want)
		}
	}
}
