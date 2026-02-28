package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"async-job-system/internal/models"
	"async-job-system/internal/repository"

	"github.com/google/uuid"
)

type Queue interface {
	Enqueue(ctx context.Context, payload string) error
	EnqueueDLQ(ctx context.Context, payload string) error
}

type JobService struct {
	repo         repository.JobRepository
	queue        Queue
	logger       *slog.Logger
	maxRetries   int
	processDelay time.Duration
}

func NewJobService(repo repository.JobRepository, queue Queue, logger *slog.Logger, maxRetries int, processDelay time.Duration) *JobService {
	return &JobService{
		repo:         repo,
		queue:        queue,
		logger:       logger,
		maxRetries:   maxRetries,
		processDelay: processDelay,
	}
}

func (s *JobService) CreateJob(ctx context.Context, payload json.RawMessage) (*models.Job, error) {
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}

	now := time.Now().UTC()
	job := &models.Job{
		ID:         uuid.NewString(),
		Payload:    payload,
		Status:     models.JobStatusPending,
		RetryCount: 0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.repo.Create(ctx, job); err != nil {
		return nil, err
	}
	if err := s.queue.Enqueue(ctx, job.ID); err != nil {
		return nil, err
	}

	s.logger.Info("job created", "job_id", job.ID)
	return job, nil
}

func (s *JobService) GetJob(ctx context.Context, id string) (*models.Job, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *JobService) ProcessJob(ctx context.Context, jobID string) error {
	job, err := s.repo.GetByID(ctx, jobID)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateStatus(ctx, jobID, models.JobStatusProcessing, job.RetryCount, nil, nil); err != nil {
		return err
	}

	if err := s.executeJob(ctx, job); err != nil {
		return s.retryOrFail(ctx, job, err)
	}

	completedAt := time.Now().UTC()
	if err := s.repo.UpdateStatus(ctx, jobID, models.JobStatusCompleted, job.RetryCount, nil, &completedAt); err != nil {
		return err
	}

	s.logger.Info("job completed", "job_id", jobID, "retry_count", job.RetryCount)
	return nil
}

func (s *JobService) executeJob(ctx context.Context, job *models.Job) error {
	type payloadData struct {
		FailTimes int `json:"fail_times"`
	}

	var payload payloadData
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(s.processDelay):
	}

	if payload.FailTimes > 0 && job.RetryCount < payload.FailTimes {
		return fmt.Errorf("simulated failure: retry %d/%d", job.RetryCount+1, payload.FailTimes)
	}

	return nil
}

func (s *JobService) retryOrFail(ctx context.Context, job *models.Job, processErr error) error {
	nextRetry := job.RetryCount + 1
	errMsg := processErr.Error()

	if nextRetry <= s.maxRetries {
		if err := s.repo.UpdateStatus(ctx, job.ID, models.JobStatusPending, nextRetry, &errMsg, nil); err != nil {
			return err
		}
		if err := s.queue.Enqueue(ctx, job.ID); err != nil {
			return err
		}
		s.logger.Warn("job failed, retrying", "job_id", job.ID, "retry", nextRetry)
		return nil
	}

	if err := s.repo.UpdateStatus(ctx, job.ID, models.JobStatusFailed, nextRetry, &errMsg, nil); err != nil {
		return err
	}

	dlqMessage, err := json.Marshal(map[string]any{
		"job_id":      job.ID,
		"error":       errMsg,
		"retry_count": nextRetry,
		"failed_at":   time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("build dlq payload: %w", err)
	}
	if err := s.queue.EnqueueDLQ(ctx, string(dlqMessage)); err != nil {
		return err
	}

	s.logger.Error("job moved to dead-letter queue", "job_id", job.ID)
	return nil
}
