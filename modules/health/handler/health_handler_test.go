package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestHealthCheck(t *testing.T) {
	os.Setenv("APP_INSTANCE_ID", "test-pod-1")
	defer os.Unsetenv("APP_INSTANCE_ID")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewHealthHandler()
	if err := h.Check(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if node := rec.Header().Get("X-Backend-Node"); node != "test-pod-1" {
		t.Fatalf("expected X-Backend-Node to be test-pod-1, got: %s", node)
	}

	var res map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	data, ok := res["data"].(map[string]interface{})
	if !ok || data["instance"] != "test-pod-1" {
		t.Fatalf("expected instance in data payload to be test-pod-1, got: %v", data)
	}
}
