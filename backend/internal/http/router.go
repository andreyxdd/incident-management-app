package http

import (
	"log/slog"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"

	"live-coding/internal/contract"
	"live-coding/internal/incidents"
)

type Deps struct {
	Log            *slog.Logger
	DB             *gorm.DB
	SwaggerEnabled bool
	OpenAPIDoc     *openapi3.T
}

func NewRouter(d Deps) (chi.Router, error) {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(RequestID)
	r.Use(CORS())
	r.Use(AuthStub)

	SetOpenAPIYAML(contract.OpenAPIYAML)
	MountSwagger(r, d.SwaggerEnabled)

	r.Get("/health", Health)

	if d.OpenAPIDoc != nil {
		validate, err := ValidationMiddleware(d.OpenAPIDoc)
		if err != nil {
			return nil, err
		}
		r.Group(func(r chi.Router) {
			r.Use(validate)
			mountIncidents(r, d)
		})
	} else {
		mountIncidents(r, d)
	}

	return r, nil
}

func mountIncidents(r chi.Router, d Deps) {
	users := &incidents.UsersHandler{DB: d.DB}
	r.Get("/api/v1/users", users.List)

	inc := &incidents.IncidentsHandler{DB: d.DB}
	r.Get("/api/v1/incidents", inc.List)
	r.Post("/api/v1/incidents", inc.Create)
	r.Get("/api/v1/incidents/{id}", inc.Get)
	r.Patch("/api/v1/incidents/{id}", inc.Patch)
}
