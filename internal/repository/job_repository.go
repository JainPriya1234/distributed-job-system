package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"async-job-system/internal/models"
)

var ErrJobNotFound = errors.New("job not found")

type JobRepository interface {
	InitSchema(ctx context.Context) error
	Create(ctx context.Context, job *models.Job) error
	GetByID(ctx context.Context, id string) (*models.Job, error)
	UpdateStatus(ctx context.Context, id string, status models.JobStatus, retryCount int, errorMsg *string, completedAt *time.Time) error
	Ping(ctx context.Context) error
}

type PostgresJobRepository struct {
	db *sql.DB
}

func NewPostgresJobRepository(db *sql.DB) *PostgresJobRepository {
	return &PostgresJobRepository{db: db}
}

func (r *PostgresJobRepository) InitSchema(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS jobs (
		id UUID PRIMARY KEY,
		payload JSONB NOT NULL,
		status TEXT NOT NULL,
		retry_count INTEGER NOT NULL DEFAULT 0,
		error_message TEXT,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL,
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
		completed_at TIMESTAMP WITH TIME ZONE
	);
	CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs (status);
	`
	_, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("init schema: %w", err)
	}
	return nil
}

func (r *PostgresJobRepository) Create(ctx context.Context, job *models.Job) error {
	query := `
	INSERT INTO jobs (id, payload, status, retry_count, error_message, created_at, updated_at, completed_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.ExecContext(ctx, query, job.ID, job.Payload, job.Status, job.RetryCount, job.ErrorMsg, job.CreatedAt, job.UpdatedAt, job.CompletedAt)
	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}
	return nil
}

func (r *PostgresJobRepository) GetByID(ctx context.Context, id string) (*models.Job, error) {
	query := `
	SELECT id, payload, status, retry_count, error_message, created_at, updated_at, completed_at
	FROM jobs WHERE id = $1`

	job := &models.Job{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&job.ID,
		&job.Payload,
		&job.Status,
		&job.RetryCount,
		&job.ErrorMsg,
		&job.CreatedAt,
		&job.UpdatedAt,
		&job.CompletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrJobNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get job: %w", err)
	}
	return job, nil
}

func (r *PostgresJobRepository) UpdateStatus(ctx context.Context, id string, status models.JobStatus, retryCount int, errorMsg *string, completedAt *time.Time) error {
	query := `
	UPDATE jobs
	SET status = $2, retry_count = $3, error_message = $4, completed_at = $5, updated_at = NOW()
	WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, status, retryCount, errorMsg, completedAt)
	if err != nil {
		return fmt.Errorf("update job status: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return ErrJobNotFound
	}
	return nil
}

func (r *PostgresJobRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}
