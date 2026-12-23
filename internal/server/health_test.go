package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	server := NewHTTPServer(":8010")
	for method, want := range map[string]int{"GET": http.StatusOK, "POST": http.StatusMethodNotAllowed} {
		recorder := httptest.NewRecorder()
		server.mux.ServeHTTP(recorder, httptest.NewRequest(method, "/health", nil))
		if recorder.Code != want {
			t.Fatalf("%s /health returned %d, want %d", method, recorder.Code, want)
		}
	}
}
