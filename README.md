# Async Job Processing System (Beginner Friendly)

Simple backend service in Go for async jobs.

## What this project does

- API receives a job request.
- API stores job in PostgreSQL.
- API pushes job ID to Redis queue.
- Worker reads queue and processes jobs.
- You can check job status anytime.

## Endpoints

- `POST /jobs` -> create job
- `GET /jobs/:id` -> get job status
- `GET /health` -> check DB + Redis health

## Required software

- Go (already installed)
- Redis
- PostgreSQL

## Folder structure

```text
cmd/
  server/main.go
  worker/main.go

internal/
  api/
    handler.go
    router.go
  queue/
    redis.go
  worker/
    worker.go
    pool.go
  service/
    job_service.go
  repository/
    job_repository.go
  models/
    job.go
  config/
    config.go

pkg/
  logger/
```

## Run locally (no Docker)

Open 3 terminals.

### Terminal 1: Start Redis

```bash
redis-server
```

### Terminal 2: Start PostgreSQL (if not already running)

```bash
brew services start postgresql@16
createdb jobsdb
```

If `jobsdb` already exists, ignore the error.

### Terminal 2: Run API server

```bash
go run cmd/server/main.go
```

### Terminal 3: Run worker

```bash
go run cmd/worker/main.go
```

## Quick test

### 1. Health check

```bash
curl http://localhost:8080/health
```

Expected:

```json
{"status":"ok"}
```

### 2. Create a job

```bash
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"task":"demo","fail_times":1}'
```

You will get `id` in response.

### 3. Check status

```bash
curl http://localhost:8080/jobs/<job-id>
```

Status values:

- `pending`
- `processing`
- `completed`
- `failed`

## Retry behavior

- If job fails, it retries up to 3 times (`JOB_MAX_RETRIES`).
- After max retries, job goes to dead-letter queue in Redis (`jobs:dlq`).

## Optional: Docker services

If you want Redis + Postgres in Docker later:

```bash
docker compose up -d
```

Then run API and worker the same way.
