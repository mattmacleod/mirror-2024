package server

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestAssetsAreCached(t *testing.T) {
	s := &Server{router: gin.New()}
	s.addStaticHandler()

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, httptest.NewRequest("GET", "/assets/test.js", nil))
	if got := w.Header().Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("got Cache-Control %q", got)
	}
}

func TestConfigIsEscaped(t *testing.T) {
	s := &Server{router: gin.New()}
	s.addStaticHandler()
	s.router.GET("/", handleUI(map[string]interface{}{"title": "</script>{{x}}"}))

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if body := w.Body.String(); !strings.Contains(body, `window.config={"title":"\u003c/script\u003e{{x}}"}`) {
		t.Errorf("got %s", body)
	}
}

func TestStartFailsIfPortIsTaken(t *testing.T) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	s := &Server{router: gin.New()}
	failed := make(chan error, 1)
	go func() { failed <- s.listenAndServe(listener.Addr().String()) }()

	select {
	case err := <-failed:
		if err == nil {
			t.Error("expected an error")
		}
	case <-time.After(5 * time.Second):
		t.Error("server did not return")
	}
}
