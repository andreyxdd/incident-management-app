package incidents

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"gorm.io/gorm"

	"live-coding/internal/contract"
	"live-coding/internal/response"
)

type UsersHandler struct {
	DB *gorm.DB
}

func (h *UsersHandler) List(w http.ResponseWriter, _ *http.Request) {
	var rows []UserModel
	if err := h.DB.Order("name asc").Find(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]contract.User, len(rows))
	for i, r := range rows {
		out[i] = toUser(r)
	}
	response.JSON(w, http.StatusOK, out)
}

type IncidentsHandler struct {
	DB *gorm.DB
}

func (h *IncidentsHandler) List(w http.ResponseWriter, r *http.Request) {
	maybeArtificialDelay()
	offset := parseIntDefault(r.URL.Query().Get("offset"), 0)
	limit := parseIntDefault(r.URL.Query().Get("limit"), 20)
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	var total int64
	if err := h.DB.Model(&IncidentModel{}).Count(&total).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	var rows []IncidentModel
	if err := h.DB.Order("created_at desc").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	items := make([]contract.Incident, len(rows))
	for i, row := range rows {
		items[i] = toIncident(row)
	}
	response.JSON(w, http.StatusOK, contract.IncidentListResponse{
		Items:  items,
		Total:  int(total),
		Offset: offset,
		Limit:  limit,
	})
}

func (h *IncidentsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req contract.CreateIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	fields := ValidateCreate(req)
	if req.ResponsibleUserId != nil {
		if err := h.validateUserID(req.ResponsibleUserId.String()); err != nil {
			fields["responsible_user_id"] = "unknown user"
		}
	}
	if len(fields) > 0 {
		response.ValidationError(w, fields)
		return
	}

	row := IncidentModel{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Severity:    string(req.Severity),
		Status:      "open",
	}
	if req.ResponsibleUserId != nil {
		s := req.ResponsibleUserId.String()
		row.ResponsibleUserID = &s
	}
	if err := h.DB.Create(&row).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, toIncident(row))
}

func (h *IncidentsHandler) Get(w http.ResponseWriter, r *http.Request) {
	maybeArtificialDelay()
	id := chi.URLParam(r, "id")
	var row IncidentModel
	if err := h.DB.First(&row, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	response.JSON(w, http.StatusOK, toIncident(row))
}

func (h *IncidentsHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req contract.PatchIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var row IncidentModel
	if err := h.DB.First(&row, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}

	if req.Status != nil {
		row.Status = string(*req.Status)
	}
	if req.ResponsibleUserId != nil {
		if err := h.validateUserID(req.ResponsibleUserId.String()); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid responsible_user_id")
			return
		}
		s := req.ResponsibleUserId.String()
		row.ResponsibleUserID = &s
	}

	if err := h.DB.Save(&row).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, toIncident(row))
}

func (h *IncidentsHandler) validateUserID(id string) error {
	var n int64
	if err := h.DB.Model(&UserModel{}).Where("id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func toUser(r UserModel) contract.User {
	id, _ := parseUUID(r.ID)
	email := openapi_types.Email(r.Email)
	return contract.User{Id: id, Name: r.Name, Email: email}
}

func toIncident(r IncidentModel) contract.Incident {
	id, _ := parseUUID(r.ID)
	inc := contract.Incident{
		Id:          id,
		Title:       r.Title,
		Description: r.Description,
		Severity:    contract.Severity(r.Severity),
		Status:      contract.IncidentStatus(r.Status),
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
	if r.ResponsibleUserID != nil {
		uid, _ := parseUUID(*r.ResponsibleUserID)
		inc.ResponsibleUserId = &uid
	}
	return inc
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
