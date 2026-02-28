package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type Pool struct {
	count       int
	queue       Queue
	processor   Processor
	pollTimeout time.Duration
	logger      *slog.Logger
	wg          sync.WaitGroup
}

func NewPool(count int, queue Queue, processor Processor, pollTimeout time.Duration, logger *slog.Logger) *Pool {
	return &Pool{
		count:       count,
		queue:       queue,
		processor:   processor,
		pollTimeout: pollTimeout,
		logger:      logger,
	}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 1; i <= p.count; i++ {
		w := New(i, p.queue, p.processor, p.pollTimeout, p.logger)
		p.wg.Add(1)
		go func(worker *Worker) {
			defer p.wg.Done()
			worker.Start(ctx)
		}(w)
	}
}

func (p *Pool) Wait() {
	p.wg.Wait()
}
