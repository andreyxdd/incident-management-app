package ws

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

const redisChannel = "livecoding:ws"

// SubscribeRedis forwards pub/sub messages to connected clients.
func (h *Hub) SubscribeRedis(rdb *redis.Client) {
	sub := rdb.Subscribe(context.Background(), redisChannel)
	ch := sub.Channel()
	go func() {
		for msg := range ch {
			var m Message
			if json.Unmarshal([]byte(msg.Payload), &m) == nil {
				h.Broadcast(m)
			}
		}
	}()
}

// PublishRedis sends a message via Redis (worker → API hub).
func PublishRedis(ctx context.Context, rdb *redis.Client, msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return rdb.Publish(ctx, redisChannel, data).Err()
}
