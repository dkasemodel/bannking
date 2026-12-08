package web_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/dkasemodel/account/src/infra/shared/web"
)

// failingWriter is a ResponseWriter whose body writes always fail.
type failingWriter struct {
	header http.Header
	status int
}

func (w *failingWriter) Header() http.Header        { return w.header }
func (w *failingWriter) WriteHeader(statusCode int) { w.status = statusCode }
func (w *failingWriter) Write([]byte) (int, error)  { return 0, errors.New("broken pipe") }

// captureLogs points the logger at a buffer and restores it when the test ends.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	previousOutput := logging.LOG_OUTPUT
	t.Cleanup(func() {
		logging.LOG_OUTPUT = previousOutput
		logging.Initialize()
	})

	var buf bytes.Buffer
	logging.LOG_OUTPUT = &buf
	logging.Initialize()
	return &buf
}

func TestWriteJsonResponse(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       any
		location   string
		wantBody   string
	}{
		{name: "struct with location", statusCode: http.StatusCreated, body: struct {
			ID int `json:"id"`
		}{ID: 1}, location: "/accounts/1", wantBody: `{"id":1}`},
		{name: "map", statusCode: http.StatusOK, body: map[string]string{"a": "b"}, wantBody: `{"a":"b"}`},
		{name: "nil body", statusCode: http.StatusOK, body: nil, wantBody: `null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			web.WriteJsonResponse(rec, tt.statusCode, tt.body, tt.location)

			if rec.Code != tt.statusCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.statusCode)
			}
			if got := rec.Header().Get(web.ContentTypeHeader); got != web.ContentTypeJSON {
				t.Errorf("Content-Type = %q, want %q", got, web.ContentTypeJSON)
			}
			if got := rec.Header().Get(web.LocationHeader); got != tt.location {
				t.Errorf("Location = %q, want %q", got, tt.location)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestWriteErrorResponse(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		err        error
		wantBody   string
	}{
		{name: "not found", statusCode: http.StatusNotFound, err: errors.New("account not found"), wantBody: `{"message":"account not found"}`},
		{name: "bad request", statusCode: http.StatusBadRequest, err: errors.New(`invalid "doc"`), wantBody: `{"message":"invalid \"doc\""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			web.WriteErrorResponse(rec, tt.statusCode, tt.err)

			if rec.Code != tt.statusCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.statusCode)
			}
			if got := rec.Header().Get(web.ContentTypeHeader); got != web.ContentTypeJSON {
				t.Errorf("Content-Type = %q, want %q", got, web.ContentTypeJSON)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestWriteErrorResponseLogsEncodeFailure(t *testing.T) {
	logs := captureLogs(t)
	w := &failingWriter{header: http.Header{}}

	web.WriteErrorResponse(w, http.StatusInternalServerError, errors.New("boom"))

	if w.status != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", w.status, http.StatusInternalServerError)
	}
	if got := w.header.Get(web.ContentTypeHeader); got != web.ContentTypeJSON {
		t.Errorf("Content-Type = %q, want %q", got, web.ContentTypeJSON)
	}
	if out := logs.String(); !strings.Contains(out, "level=ERROR") || !strings.Contains(out, "broken pipe") {
		t.Errorf("logs = %q, want an ERROR entry with the encode failure", out)
	}
}
