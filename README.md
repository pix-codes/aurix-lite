# AurixPay Lite

Small payments application for the developer interview assessment. Go + Fiber backend with PostgreSQL, Redis, Redis Streams and OpenSearch; a Vue 3 frontend is planned for a later phase.

## Services

| Service         | Port         | Responsibility                                                                                                 |
| --------------- | ------------ | -------------------------------------------------------------------------------------------------------------- |
| `core-service`  | HTTPS 8443   | Auth, accounts, beneficiaries, transfers, history, staff review, outbox publisher, cache invalidation consumer |
| `audit-service` | HTTPS 8444   | Redis Stream consumer, audit log, notifications, OpenSearch indexing                                           |
| `postgres`      | 54322 (host) | Core and audit databases                                                                                       |
| `redis`         | 6379         | Login rate limits, dashboard cache, event stream                                                               |
| `opensearch`    | 9200         | Transaction search index                                                                                       |


## Run locally

```sh
cp .env.example .env
sh infrastructure/tls/generate.sh
docker compose up --build
curl -k https://localhost:8443/healthz
curl -k https://localhost:8444/healthz
```


Seeded users (password `password123` for all):

| Email              | Role     |
| ------------------ | -------- |
| `alice@aurix.test` | customer |
| `bob@aurix.test`   | customer |
| `staff@aurix.test` | staff    |

Log in with `POST /api/v1/auth/login`, then send the returned token as `Authorization: Bearer <token>`.

## Tests

```sh
cd backend
go test ./...
```

Database and OpenSearch integration suites need the containers running:

```sh
TEST_DATABASE_URL='postgres://aurix:change_me@localhost:54322/aurix_test?sslmode=disable' \
  go test -tags=integration ./internal/core/infrastructure/postgres
TEST_AUDIT_DATABASE_URL='postgres://aurix:change_me@localhost:54322/aurix_audit_test?sslmode=disable' \
  go test -tags=integration ./internal/audit/infrastructure/postgres
TEST_OPENSEARCH_URL='http://localhost:9200' \
  go test -tags=integration ./internal/platform/search
TEST_REDIS_URL='redis://localhost:6379/0' \
  go test -tags=integration ./internal/platform/messaging
```

The `aurix_test`, `aurix_audit_test` and `aurix_audit` databases must exist; `aurix_audit` is created automatically on a fresh Compose volume.

## Reindex

OpenSearch is updated from transfer events. To backfill from PostgreSQL:

```sh
docker exec aurixpay-lite-core-service-1 /reindex
```



## Limitations
Single currency (USD, integer minor units), internal wallet accounts only, no FX/fees/reversals.
