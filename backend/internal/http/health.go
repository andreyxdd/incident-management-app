package http

import (
	"net/http"

	"live-coding/internal/contract"
	"live-coding/internal/response"
)

func Health(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, contract.HealthResponse{Status: contract.Ok})
}

func WriteJSON(w http.ResponseWriter, status int, v any)  { response.JSON(w, status, v) }
func WriteError(w http.ResponseWriter, status int, msg string) { response.Error(w, status, msg) }
