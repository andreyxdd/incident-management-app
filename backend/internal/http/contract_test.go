package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"live-coding/internal/contract"
	httpx "live-coding/internal/http"
)

func apiRequest(method, path string, body *bytes.Buffer) *http.Request {
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, path, body)
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Host = "localhost:8080"
	req.URL.Scheme = "http"
	req.URL.Host = "localhost:8080"
	return req
}

func TestContractHealth(t *testing.T) {
	doc, err := httpx.LoadOpenAPIDoc(contract.OpenAPIYAML)
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	r.Get("/health", httpx.Health)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, apiRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if err := httpx.ValidateJSONResponse(doc, http.MethodGet, "http://localhost:8080/health", 200, rec.Body.Bytes()); err != nil {
		t.Fatal(err)
	}
}

func TestContractInvalidItemBody(t *testing.T) {
	doc, err := httpx.LoadOpenAPIDoc(contract.OpenAPIYAML)
	if err != nil {
		t.Fatal(err)
	}
	validate, err := httpx.ValidationMiddleware(doc)
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	r.Use(validate)
	r.Post("/api/v1/items", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusCreated, contract.Item{Id: 1, Name: "x"})
	})

	body := bytes.NewBufferString(`{}`)
	req := apiRequest(http.MethodPost, "/api/v1/items", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestContractInvalidIncident(t *testing.T) {
	doc, err := httpx.LoadOpenAPIDoc(contract.OpenAPIYAML)
	if err != nil {
		t.Fatal(err)
	}
	validate, err := httpx.ValidationMiddleware(doc)
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	r.Use(validate)
	r.Post("/api/v1/incidents", func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("handler should not run")
	})

	body := bytes.NewBufferString(`{}`)
	req := apiRequest(http.MethodPost, "/api/v1/incidents", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Error  string            `json:"error"`
		Fields map[string]string `json:"fields"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v body=%s", err, rec.Body.String())
	}
	if resp.Error != "validation failed" {
		t.Fatalf("error=%q", resp.Error)
	}
	if len(resp.Fields) == 0 {
		t.Fatal("expected fields")
	}
}

func TestGeneralityPlatformRoutes(t *testing.T) {
	r := chi.NewRouter()
	r.Get("/health", httpx.Health)
	found := false
	_ = chi.Walk(r, func(m, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if m == "GET" && route == "/health" {
			found = true
		}
		return nil
	})
	if !found {
		t.Fatal("platform health route missing")
	}
}

func TestContractHealthJSONShape(t *testing.T) {
	doc, err := httpx.LoadOpenAPIDoc(contract.OpenAPIYAML)
	if err != nil {
		t.Fatal(err)
	}
	hr := contract.HealthResponse{Status: contract.Ok}
	b, _ := json.Marshal(hr)
	if err := httpx.ValidateJSONResponse(doc, http.MethodGet, "http://localhost:8080/health", 200, b); err != nil {
		t.Fatal(err)
	}
}

func TestGenerality(t *testing.T) {
	r := chi.NewRouter()
	r.Get("/health", httpx.Health)
	if httpx.DemoRoutesRegistered(r) {
		t.Fatal("platform-only router should not register demo routes")
	}
}
