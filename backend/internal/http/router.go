package http

import (
	"log/slog"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/hibiken/asynq"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"

	"live-coding/internal/contract"
	"live-coding/internal/demo"
	"live-coding/internal/incidents"
	"live-coding/internal/sse"
	"live-coding/internal/ws"
)

type Deps struct {
	Log            *slog.Logger
	DB             *gorm.DB
	Mongo          *mongo.Client
	MongoEnabled   bool
	AsynqClient    *asynq.Client
	Hub            *ws.Hub
	SSE            *sse.Broker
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
	r.Get("/ws", d.Hub.ServeHTTP)
	r.Get("/sse/stream", d.SSE.ServeHTTP)

	if d.OpenAPIDoc != nil {
		validate, err := ValidationMiddleware(d.OpenAPIDoc)
		if err != nil {
			return nil, err
		}
		r.Group(func(r chi.Router) {
			r.Use(validate)
			mountDemo(r, d)
			mountIncidents(r, d)
		})
	} else {
		mountDemo(r, d)
	}

	return r, nil
}

func mountDemo(r chi.Router, d Deps) {
	items := &demo.ItemsHandler{DB: d.DB}
	r.Get("/api/v1/items", items.List)
	r.Post("/api/v1/items", items.Create)
	r.Get("/api/v1/items/{id}", items.Get)
	r.Delete("/api/v1/items/{id}", items.Delete)

	var col *mongo.Collection
	if d.MongoEnabled && d.Mongo != nil {
		col = d.Mongo.Database("livecoding").Collection("records")
	}
	records := &demo.RecordsHandler{Col: col}
	r.Get("/api/v1/records", records.List)
	r.Post("/api/v1/records", records.Create)

	jobs := &demo.JobsHandler{Client: d.AsynqClient}
	r.Post("/api/v1/jobs/enqueue", jobs.Enqueue)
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
