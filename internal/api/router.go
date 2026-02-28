package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type compositeHealth struct {
	checks []HealthChecker
}

func (h *compositeHealth) Ping(ctx context.Context) error {
	for _, check := range h.checks {
		if err := check.Ping(ctx); err != nil {
			return err
		}
	}
	return nil
}

func NewRouter(handler *Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())

	r.GET("/health", handler.Health)
	r.POST("/jobs", handler.CreateJob)
	r.GET("/jobs/:id", handler.GetJob)

	return r
}

func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf(":%s", addr),
		Handler: handler,
	}
}

func NewHealthChecker(checks ...HealthChecker) HealthChecker {
	return &compositeHealth{checks: checks}
}
