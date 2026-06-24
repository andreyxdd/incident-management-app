package demo

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hibiken/asynq"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"

	"live-coding/internal/contract"
	"live-coding/internal/response"
)

type ItemModel struct {
	ID        int64     `gorm:"primaryKey"`
	Name      string    `gorm:"size:255;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (ItemModel) TableName() string { return "items" }

type ItemsHandler struct {
	DB *gorm.DB
}

func (h *ItemsHandler) List(w http.ResponseWriter, _ *http.Request) {
	var rows []ItemModel
	if err := h.DB.Order("id desc").Find(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]contract.Item, len(rows))
	for i, r := range rows {
		out[i] = toItem(r)
	}
	response.JSON(w, http.StatusOK, out)
}

func (h *ItemsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req contract.CreateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	row := ItemModel{Name: req.Name}
	if err := h.DB.Create(&row).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, toItem(row))
}

func (h *ItemsHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var row ItemModel
	if err := h.DB.First(&row, id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	response.JSON(w, http.StatusOK, toItem(row))
}

func (h *ItemsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	res := h.DB.Delete(&ItemModel{}, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toItem(r ItemModel) contract.Item {
	return contract.Item{
		Id:        r.ID,
		Name:      r.Name,
		CreatedAt: r.CreatedAt,
	}
}

type RecordsHandler struct {
	Col *mongo.Collection
}

func (h *RecordsHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.Col == nil {
		response.JSON(w, http.StatusOK, []contract.Record{})
		return
	}
	cur, err := h.Col.Find(r.Context(), bson.M{})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer cur.Close(r.Context())
	var docs []recordDoc
	if err := cur.All(r.Context(), &docs); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]contract.Record, len(docs))
	for i, d := range docs {
		out[i] = d.toRecord()
	}
	response.JSON(w, http.StatusOK, out)
}

func (h *RecordsHandler) Create(w http.ResponseWriter, r *http.Request) {
	if h.Col == nil {
		response.Error(w, http.StatusServiceUnavailable, "mongo disabled")
		return
	}
	var req contract.CreateRecordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	doc := recordDoc{
		ID:        primitive.NewObjectID(),
		Payload:   req.Payload,
		CreatedAt: time.Now().UTC(),
	}
	if _, err := h.Col.InsertOne(r.Context(), doc); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, doc.toRecord())
}

type recordDoc struct {
	ID        primitive.ObjectID `bson:"_id"`
	Payload   map[string]any     `bson:"payload"`
	CreatedAt time.Time          `bson:"created_at"`
}

func (d recordDoc) toRecord() contract.Record {
	return contract.Record{
		Id:        d.ID.Hex(),
		Payload:   d.Payload,
		CreatedAt: d.CreatedAt,
	}
}

type JobsHandler struct {
	Client *asynq.Client
}

func (h *JobsHandler) Enqueue(w http.ResponseWriter, r *http.Request) {
	var req contract.JobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	payload, _ := json.Marshal(req)
	task := asynq.NewTask("demo:process", payload)
	info, err := h.Client.Enqueue(task)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusAccepted, contract.JobResponse{
		Id:     info.ID,
		Status: contract.Queued,
	})
}

func MigrateItems(db *gorm.DB) error {
	return db.AutoMigrate(&ItemModel{})
}

func parseID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// EnsureMongoIndexes optional hook for production; noop in template.
func EnsureMongoIndexes(_ context.Context, _ *mongo.Collection) error { return nil }
