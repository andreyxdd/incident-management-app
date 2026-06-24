package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"

	"live-coding/internal/contract"
	httpx "live-coding/internal/http"
)

func TestParseOpenAPIRequestError(t *testing.T) {
	doc, err := httpx.LoadOpenAPIDoc(contract.OpenAPIYAML)
	if err != nil {
		t.Fatal(err)
	}
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}
	body := bytes.NewBufferString(`{}`)
	req := apiRequest(http.MethodPost, "/api/v1/incidents", body)
	req.Header.Set("Content-Type", "application/json")
	route, params, err := router.FindRoute(req)
	if err != nil {
		t.Fatal(err)
	}
	err = openapi3filter.ValidateRequest(context.Background(), &openapi3filter.RequestValidationInput{
		Request: req, Route: route, PathParams: params,
		Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
	fields := httpx.ParseOpenAPIRequestError(err)
	if fields["title"] != "required" {
		t.Fatalf("title=%q fields=%v", fields["title"], fields)
	}
}

func TestValidationErrorResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.WriteValidationError(rec, map[string]string{"title": "required"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "validation failed" {
		t.Fatalf("error=%v", body["error"])
	}
	fields, ok := body["fields"].(map[string]any)
	if !ok || fields["title"] != "required" {
		t.Fatalf("fields=%v", body["fields"])
	}
}
