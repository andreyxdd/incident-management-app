package incidents_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"live-coding/internal/contract"
	"live-coding/internal/incidents"
)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := incidents.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func jsonReq(method, path string, body any) *http.Request {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestListUsersSeeded(t *testing.T) {
	h := &incidents.UsersHandler{DB: testDB(t)}
	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/api/v1/users", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var users []contract.User
	if err := json.NewDecoder(rec.Body).Decode(&users); err != nil {
		t.Fatal(err)
	}
	if len(users) != 5 {
		t.Fatalf("want 5 users got %d", len(users))
	}
}

func TestCreateAndGetIncident(t *testing.T) {
	h := &incidents.IncidentsHandler{DB: testDB(t)}
	rec := httptest.NewRecorder()
	h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", contract.CreateIncidentRequest{
		Title: "DB outage", Description: "Primary replica down",
		Severity: contract.Critical,
	}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status %d body=%s", rec.Code, rec.Body.String())
	}
	var created contract.Incident
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Id.String() == "" {
		t.Fatal("expected server-generated uuid")
	}

	r := chi.NewRouter()
	r.Get("/api/v1/incidents/{id}", h.Get)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/v1/incidents/"+created.Id.String(), nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("get status %d", rec2.Code)
	}
}

func TestCreateIncidentInvalidUser(t *testing.T) {
	h := &incidents.IncidentsHandler{DB: testDB(t)}
	bad := "99999999-9999-9999-9999-999999999999"
	rec := httptest.NewRecorder()
	h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", map[string]any{
		"title": "x", "description": "y", "severity": "high",
		"responsible_user_id": bad,
	}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rec.Code)
	}
	var resp struct {
		Error  string            `json:"error"`
		Fields map[string]string `json:"fields"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Fields["responsible_user_id"] != "unknown user" {
		t.Fatalf("fields=%v", resp.Fields)
	}
}

func TestListIncidentsPagination(t *testing.T) {
	h := &incidents.IncidentsHandler{DB: testDB(t)}
	for range 3 {
		rec := httptest.NewRecorder()
		h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", contract.CreateIncidentRequest{
			Title: "t", Description: "d", Severity: contract.Low,
		}))
		if rec.Code != http.StatusCreated {
			t.Fatal(rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/api/v1/incidents?offset=0&limit=2", nil))
	var list contract.IncidentListResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if list.Total != 3 || len(list.Items) != 2 || list.Limit != 2 {
		t.Fatalf("total=%d items=%d limit=%d", list.Total, len(list.Items), list.Limit)
	}
}

func TestPatchIncident(t *testing.T) {
	h := &incidents.IncidentsHandler{DB: testDB(t)}
	rec := httptest.NewRecorder()
	h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", contract.CreateIncidentRequest{
		Title: "t", Description: "d", Severity: contract.Medium,
	}))
	var created contract.Incident
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	userID := "11111111-1111-1111-1111-111111111111"
	uid, err := uuid.Parse(userID)
	if err != nil {
		t.Fatal(err)
	}
	uidTyped := openapi_types.UUID(uid)
	status := contract.PatchIncidentStatusInProgress
	patchBody := contract.PatchIncidentRequest{Status: &status, ResponsibleUserId: &uidTyped}

	r := chi.NewRouter()
	r.Patch("/api/v1/incidents/{id}", h.Patch)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, jsonReq(http.MethodPatch, "/api/v1/incidents/"+created.Id.String(), patchBody))
	if rec2.Code != http.StatusOK {
		t.Fatalf("patch status %d body=%s", rec2.Code, rec2.Body.String())
	}
	var patched contract.Incident
	if err := json.NewDecoder(rec2.Body).Decode(&patched); err != nil {
		t.Fatal(err)
	}
	if patched.Status != contract.IncidentStatusInProgress {
		t.Fatalf("status %s", patched.Status)
	}
	if patched.ResponsibleUserId == nil || patched.ResponsibleUserId.String() != userID {
		t.Fatal("assignee not set")
	}
}

func TestCreateIncidentAlwaysOpen(t *testing.T) {
	h := &incidents.IncidentsHandler{DB: testDB(t)}

	rec := httptest.NewRecorder()
	h.Create(rec, jsonReq(http.MethodPost, "/api/v1/incidents", map[string]any{
		"title": "t", "description": "d", "severity": "high",
	}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status %d body=%s", rec.Code, rec.Body.String())
	}
	var created contract.Incident
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Status != contract.IncidentStatusOpen {
		t.Fatalf("want open got %s", created.Status)
	}

	rec2 := httptest.NewRecorder()
	h.Create(rec2, jsonReq(http.MethodPost, "/api/v1/incidents", map[string]any{
		"title": "t2", "description": "d2", "severity": "low", "status": "resolved",
	}))
	if rec2.Code != http.StatusCreated {
		t.Fatalf("create with status field status %d body=%s", rec2.Code, rec2.Body.String())
	}
	var ignored contract.Incident
	if err := json.NewDecoder(rec2.Body).Decode(&ignored); err != nil {
		t.Fatal(err)
	}
	if ignored.Status != contract.IncidentStatusOpen {
		t.Fatalf("client status ignored: want open got %s", ignored.Status)
	}
}

func TestGetIncidentNotFound(t *testing.T) {
	h := &incidents.IncidentsHandler{DB: testDB(t)}
	r := chi.NewRouter()
	r.Get("/api/v1/incidents/{id}", h.Get)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/incidents/00000000-0000-0000-0000-000000000001", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404 got %d", rec.Code)
	}
}
