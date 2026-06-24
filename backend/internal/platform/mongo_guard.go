package platform

import (
	"log/slog"

	"go.mongodb.org/mongo-driver/mongo"

	"live-coding/internal/config"
)

// MustMongo returns client or nil when disabled; logs ping failures only when enabled.
func MustMongo(cfg config.Config, log *slog.Logger) *mongo.Client {
	if !cfg.MongoEnabled {
		log.Info("mongo disabled")
		return nil
	}
	client, err := NewMongo(cfg.MongoURI)
	if err != nil {
		log.Error("mongo", "err", err)
		return nil
	}
	return client
}
