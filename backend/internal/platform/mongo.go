package platform

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func NewMongo(uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	var client *mongo.Client
	err := Retry(ctx, 30, time.Second, func() error {
		pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
		defer pingCancel()
		var err error
		client, err = mongo.Connect(pingCtx, options.Client().ApplyURI(uri))
		if err != nil {
			return fmt.Errorf("mongo connect: %w", err)
		}
		if err := client.Ping(pingCtx, nil); err != nil {
			return fmt.Errorf("mongo ping: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return client, nil
}
