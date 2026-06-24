package worker

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"

	"live-coding/internal/contract"
	"live-coding/internal/sse"
	"live-coding/internal/ws"
)

const TaskDemoProcess = "demo:process"

type Processor struct {
	Log  *slog.Logger
	RDB  *redis.Client
	SSE  *sse.Broker
}

func (p *Processor) HandleDemoProcess(ctx context.Context, t *asynq.Task) error {
	var req contract.JobRequest
	if err := json.Unmarshal(t.Payload(), &req); err != nil {
		return err
	}
	p.Log.Info("job processed", "type", req.Type)
	msg := ws.Message{
		Type:    "job_done",
		Payload: map[string]any{"job_type": req.Type},
	}
	if p.RDB != nil {
		_ = ws.PublishRedis(ctx, p.RDB, msg)
	}
	if p.SSE != nil {
		p.SSE.Publish(sse.Event{Event: "job_done", Data: map[string]any{"job_type": req.Type}})
	}
	return nil
}

func NewMux(p *Processor) *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskDemoProcess, p.HandleDemoProcess)
	return mux
}
