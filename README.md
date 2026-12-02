# Job Queue and Task Scheduler

A Go service for processing background jobs. It schedules jobs, runs them with background workers, retries failures, and keeps jobs that exhaust their retries in a dead-letter queue.

## Requirements

- Go 1.25.11
- Gin for HTTP routing
- PostgreSQL with `database/sql` and pgx
- In-memory job queues and worker coordination
- Docker Compose for local services

## Run with Docker Compose

The Compose setup exposes the API on port `8080` by default and stores PostgreSQL data in the `db_data` volume. Before starting it:

1. Replace the placeholder values in the app's `DATABASE_URL`. Use `db` as the hostname.
2. Add matching `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB` values to the `db` service's environment in `docker-compose.yml`.

Start PostgreSQL first:

```powershell
docker compose up -d db
```

Apply the jobs-table migration from the repository root. For this host-side command, `DATABASE_URL` must use `localhost` and the mapped database port:

```powershell
$env:DATABASE_URL = "postgresql://user:password@localhost:5432/job_queue?sslmode=disable"
make migrate-up
```

Then build and start the API:

```powershell
$env:APP_PORT = "8081"
docker compose up --build -d app
```

The API is now available at `http://localhost:8081`. Omit the `APP_PORT` assignment to use port `8080`.

## Create a job

Send a `POST` request to `/jobs` with a JSON body:

```powershell
$body = @{
    title      = "Print a message"
    job_type   = "PRINT"
    job_status = "PENDING"
    priority   = "HIGH"
    payload    = @{
        message = "Hello from the job queue"
    }
} | ConvertTo-Json -Depth 5

Invoke-RestMethod `
    -Method Post `
    -Uri "http://localhost:8081/jobs" `
    -ContentType "application/json" `
    -Body $body
```

The `PRINT` handler writes the message to the application logs. View them with:

```powershell
docker compose logs -f app
```

Jobs are stored in PostgreSQL and scheduled for workers. Queue state and processing results are held in memory; queued work is lost if the service restarts. Use `GET /jobs` to list stored jobs.

Stop the services with:

```powershell
docker compose down
```

To also delete the stored PostgreSQL data, run:

```powershell
docker compose down --volumes
```

## Configuration

You’ll need Go 1.25.11 or later and a reachable PostgreSQL database. Set these variables in the environment or a local `.env` file:

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `DATABASE_URL` | Yes | — | PostgreSQL connection URL |
| `PORT` | No | `8080` | HTTP server port |
| `ENV` | No | `development` | Environment name |

Example `.env` values:

```dotenv
DATABASE_URL=postgresql://user:password@localhost:5432/job_queue?sslmode=disable
PORT=8080
ENV=development
```

Then run:

```powershell
go mod download
make migrate-up
make run
```

Keep real database credentials out of Git; `.env` is ignored.

## Tests

```powershell
go test ./...
```