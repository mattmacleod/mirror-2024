package feed

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func readString(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	return string(b), err
}

func TestLastGoodCopyIsKept(t *testing.T) {
	status := http.StatusInternalServerError
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(status)
		_, _ = w.Write([]byte("data"))
	}))
	defer server.Close()

	f := New("test", server.URL, time.Hour, readString)
	now := time.Now()

	if _, err := f.Get(now); err == nil {
		t.Error("expected an error before the feed has loaded")
	}

	status = http.StatusOK
	now = now.Add(retryInterval)
	if got, err := f.Get(now); err != nil || got != "data" {
		t.Errorf("expected a retry to succeed, got %q, %v", got, err)
	}

	if _, err := f.Get(now.Add(time.Minute)); err != nil || requests != 2 {
		t.Errorf("expected the cached copy, got %d requests, %v", requests, err)
	}

	status = http.StatusInternalServerError
	if got, err := f.Get(now.Add(time.Hour)); err != nil || got != "data" || requests != 3 {
		t.Errorf("expected the last good copy, got %q, %v after %d requests", got, err, requests)
	}
}

func TestErrorsDoNotContainURL(t *testing.T) {
	f := New("test", "https://127.0.0.1:1/secret", time.Hour, readString)
	if _, err := f.fetch(); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("unexpected error: %v", err)
	}
}
