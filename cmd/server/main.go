package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"async-job-system/internal/api"
	"async-job-system/internal/config"
	"async-job-system/internal/queue"
	"async-job-system/internal/repository"
	"async-job-system/internal/service"
	"async-job-system/pkg/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New(cfg.LogLevel)

	db, err := sql.Open("pgx", cfg.PostgresDSN)
	if err != nil {
		log.Error("failed to connect postgres", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	repo := repository.NewPostgresJobRepository(db)
	if err := repo.InitSchema(context.Background()); err != nil {
		log.Error("failed to init schema", "error", err)
		os.Exit(1)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	defer redisClient.Close()

	q := queue.NewRedisQueue(redisClient, cfg.JobQueueName, cfg.DeadLetterQueue)
	jobSvc := service.NewJobService(repo, q, log, cfg.JobMaxRetries, cfg.JobProcessDuration)
	health := api.NewHealthChecker(repo, q)
	h := api.NewHandler(jobSvc, health)
	r := api.NewRouter(h)
	srv := api.NewHTTPServer(cfg.ServerPort, r)

	go func() {
		log.Info("api server starting", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server shutdown failed", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("api server stopped")
}
