package incidents

import (
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type UserModel struct {
	ID    string `gorm:"primaryKey;type:uuid"`
	Name  string `gorm:"size:255;not null"`
	Email string `gorm:"size:255;not null;uniqueIndex"`
}

func (UserModel) TableName() string { return "users" }

type IncidentModel struct {
	ID                string    `gorm:"primaryKey;type:uuid"`
	Title             string    `gorm:"size:255;not null"`
	Description       string    `gorm:"type:text;not null"`
	Severity          string    `gorm:"size:32;not null"`
	Status            string    `gorm:"size:32;not null"`
	ResponsibleUserID *string   `gorm:"type:uuid"`
	CreatedAt         time.Time `gorm:"autoCreateTime"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime"`
}

func (IncidentModel) TableName() string { return "incidents" }

var seedUsers = []UserModel{
	{ID: "11111111-1111-1111-1111-111111111111", Name: "Alice Chen", Email: "alice@example.com"},
	{ID: "22222222-2222-2222-2222-222222222222", Name: "Bob Martinez", Email: "bob@example.com"},
	{ID: "33333333-3333-3333-3333-333333333333", Name: "Carol Singh", Email: "carol@example.com"},
	{ID: "44444444-4444-4444-4444-444444444444", Name: "Dan O'Brien", Email: "dan@example.com"},
	{ID: "55555555-5555-5555-5555-555555555555", Name: "Eve Nakamura", Email: "eve@example.com"},
}

func parseUUID(s string) (openapi_types.UUID, error) {
	u, err := uuid.Parse(s)
	return openapi_types.UUID(u), err
}
