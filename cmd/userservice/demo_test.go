package userservice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-template/infrastructure"
)

func TestDemoAPI(t *testing.T) {
	srv := newServer("127.0.0.1:0", infrastructure.NewMemoryUserRepository())
	for id := 1; id <= 2; id++ {
		body := strings.NewReader(`{"username":"demo","email":"demo@example.org","phone":"13000000000","password":"test-only"}`)
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/users", body))
		var user struct {
			ID       int
			Username string
		}
		if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &user) != nil || user.ID != id || user.Username != "demo" || strings.Contains(strings.ToLower(w.Body.String()), "password") {
			t.Fatalf("unexpected response: %d %s", w.Code, w.Body)
		}
	}
	if err := Demo("0.0.0.0:8010"); err == nil {
		t.Fatal("demo exposed on all interfaces")
	}
}
