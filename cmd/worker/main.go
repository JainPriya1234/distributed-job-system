package main

import (
	"context"
	"database/sql"
	"os"
	"os/signal"
	"syscall"

	"async-job-system/internal/config"
	"async-job-system/internal/queue"
	"async-job-system/internal/repository"
	"async-job-system/internal/service"
	"async-job-system/internal/worker"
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
	processor := service.NewJobService(repo, q, log, cfg.JobMaxRetries, cfg.JobProcessDuration)
	pool := worker.NewPool(cfg.WorkerConcurrency, q, processor, cfg.WorkerPollTimeout, log)

	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	log.Info("worker pool started", "concurrency", cfg.WorkerConcurrency)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	cancel()
	pool.Wait()
	log.Info("worker pool stopped")
}
