# Multi-replica integration tests

`go test ./internal/replicatest -race -count=1` runs the shared-session test against two SQLite-backed replicas.

The Postgres, Redis cron-lock, and Redis queue tests run when these variables are set:

- `OCTARQ_TEST_POSTGRES_DSN` — a disposable Postgres database.
- `OCTARQ_TEST_REDIS_URL` — a disposable Redis database.

The Core CI workflow provides both services in the `Multi-replica integration` job.
