package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"async-job-system/internal/repository"
	"async-job-system/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	jobs   *service.JobService
	health HealthChecker
}

type HealthChecker interface {
	Ping(ctx context.Context) error
}

func NewHandler(jobs *service.JobService, health HealthChecker) *Handler {
	return &Handler{jobs: jobs, health: health}
}

func (h *Handler) CreateJob(c *gin.Context) {
	payload := json.RawMessage(`{}`)
	if c.Request.ContentLength > 0 {
		var requestBody map[string]any
		if err := c.ShouldBindJSON(&requestBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "body must be valid JSON"})
			return
		}
		encoded, err := json.Marshal(requestBody)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unable to parse JSON body"})
			return
		}
		payload = encoded
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	job, err := h.jobs.CreateJob(ctx, payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create job"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"id":          job.ID,
		"status":      job.Status,
		"retry_count": job.RetryCount,
		"created_at":  job.CreatedAt,
	})
}

func (h *Handler) GetJob(c *gin.Context) {
	id := c.Param("id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	job, err := h.jobs.GetJob(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch job"})
		return
	}

	c.JSON(http.StatusOK, job)
}

func (h *Handler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.health.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
