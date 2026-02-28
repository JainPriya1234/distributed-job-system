package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"async-job-system/internal/queue"
)

type Queue interface {
	Dequeue(ctx context.Context, timeout time.Duration) (string, error)
}

type Processor interface {
	ProcessJob(ctx context.Context, jobID string) error
}

type Worker struct {
	id          int
	queue       Queue
	processor   Processor
	pollTimeout time.Duration
	logger      *slog.Logger
}

func New(id int, queue Queue, processor Processor, pollTimeout time.Duration, logger *slog.Logger) *Worker {
	return &Worker{
		id:          id,
		queue:       queue,
		processor:   processor,
		pollTimeout: pollTimeout,
		logger:      logger,
	}
}

func (w *Worker) Start(ctx context.Context) {
	w.logger.Info("worker started", "worker_id", w.id)
	defer w.logger.Info("worker stopped", "worker_id", w.id)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		jobID, err := w.queue.Dequeue(ctx, w.pollTimeout)
		if err != nil {
			if errors.Is(err, queue.ErrQueueEmpty) || errors.Is(err, context.DeadlineExceeded) {
				continue
			}
			if errors.Is(err, context.Canceled) {
				return
			}
			w.logger.Error("worker dequeue failed", "worker_id", w.id, "error", err)
			continue
		}

		w.logger.Info("job dequeued", "worker_id", w.id, "job_id", jobID)
		if err := w.processor.ProcessJob(ctx, jobID); err != nil {
			w.logger.Error("job processing error", "worker_id", w.id, "job_id", jobID, "error", err)
		}
	}
}
