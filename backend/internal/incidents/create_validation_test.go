package incidents_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"live-coding/internal/contract"
	"live-coding/internal/incidents"
)

func decodeValidation(t *testing.T, body []byte) (map[string]string, string) {
	t.Helper()
	var resp struct {
		Error  string            `json:"error"`
		Fields map[string]string `json:"fields"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("decode: %v body=%s", err, body)
	}
	return resp.Fields, resp.Error
}

func TestCreateValidationErrors(t *testing.T) {
	h := &incidents.IncidentsHandler{DB: testDB(t)}

	t.Run("empty body fields", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", map[string]any{}))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d", rec.Code)
		}
		fields, errMsg := decodeValidation(t, rec.Body.Bytes())
		if errMsg != "validation failed" {
			t.Fatalf("error=%q", errMsg)
		}
		for _, key := range []string{"title", "description", "severity"} {
			if fields[key] != "required" {
				t.Fatalf("%s=%q", key, fields[key])
			}
		}
	})

	t.Run("title too long", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", map[string]any{
			"title": strings.Repeat("a", 256), "description": "d", "severity": "low",
		}))
		fields, _ := decodeValidation(t, rec.Body.Bytes())
		if fields["title"] == "" {
			t.Fatal("expected title error")
		}
	})

	t.Run("invalid severity", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", map[string]any{
			"title": "t", "description": "d", "severity": "urgent",
		}))
		fields, _ := decodeValidation(t, rec.Body.Bytes())
		want := "must be one of: critical, high, medium, low"
		if fields["severity"] != want {
			t.Fatalf("severity=%q", fields["severity"])
		}
	})

	t.Run("unknown user", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", map[string]any{
			"title": "t", "description": "d", "severity": "high",
			"responsible_user_id": "99999999-9999-9999-9999-999999999999",
		}))
		fields, _ := decodeValidation(t, rec.Body.Bytes())
		if fields["responsible_user_id"] != "unknown user" {
			t.Fatalf("responsible_user_id=%q", fields["responsible_user_id"])
		}
	})

	t.Run("happy path unchanged", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", contract.CreateIncidentRequest{
			Title: "DB outage", Description: "Primary replica down",
			Severity: contract.Critical,
		}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
		}
	})
}
