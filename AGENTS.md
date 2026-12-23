# AGENTS.md - Book Boy Project Context

## Project Overview

**Book Boy** ([bookboy.app](https://bookboy.app)) is a cross-format reading tracker that synchronizes reading progress between physical books and audiobooks.

This is a **personal project and distributed-systems / infrastructure learning platform** — the multi-service, event-driven architecture is intentional. Prefer keeping the architectural building blocks (API, async worker, message queue, cache, SSE, reverse proxy) while keeping each piece clean, idiomatic, and free of accidental complexity.

## Architecture

```
Web (React/TS + Vite/Bun, Nginx in prod)
   │ REST + SSE (/events?token=...)
   ▼
API (Go 1.24 + Gin, port 8080) ──▶ PostgreSQL 14 (pg_trgm)
   │  │
   │  └──▶ Redis 7 (cache-aside: 10-min TTL on book/audiobook GetByID, OpenLibrary & Audible search)
   │
   ▼ RabbitMQ 3 (topic exchange: `book_events`, DLX: `book_events.dlx`)
   ├── publishes `book.created` / `audiobook.created` ──▶ Metadata Service (Python 3.12, aio_pika + httpx)
   └── consumes  `book.metadata_fetched` / `audiobook.metadata_fetched` ◀── OpenLibrary + Google Books + Audnexus
       └─ updates DB, invalidates cache, broadcasts SSE events
```

### Services & Directories

- **`api/`** — Go 1.24 + Gin REST API using raw `database/sql` + `github.com/lib/pq`, organized feature-first:
  - `cmd/server/main.go` — thin dependency wiring + graceful shutdown
  - `internal/config/` — typed env var loading and startup validation
  - `internal/platform/` — shared infrastructure:
    - `db/` — Postgres pool + embedded SQL migration runner (`migrations/001..011.sql`)
    - `cache/` — Redis `Store` wrapper
    - `events/` — RabbitMQ connection, mutex-guarded `Publisher`, and DLX/DLQ declaration helper
    - `sse/` — SSE `Hub` with context-aware client cleanup
    - `httpapi/` — CORS, JWT `AuthMiddleware`, centralized `RespondError`, and `Duration` (`HH:MM:SS` ↔ Postgres `INTERVAL`)
  - `internal/auth/` — user auth, JWT issuing/validation, `POST /auth/{register,login,demo}`, `GET /auth/me`
  - `internal/catalog/` — shared books & audiobooks, Redis-cached OpenLibrary & Audible search, and `MetadataConsumer` (DLQ-backed)
  - `internal/progress/` — user-owned progress, symmetric conversion math (`conversion.go`), ownership checks, service-level orphan cleanup
  - `bruno/` — Bruno API test collections (`local` environment)
- **`web/`** — TypeScript + React 18 SPA (Vite + Bun; Nginx with SSL in prod, `web/nginx-ssl.conf`):
  - `src/types/` — lowercase domain types matching Go API 1:1
  - `src/api/` — typed API modules (`client.ts`, `auth.ts`, `catalog.ts`, `progress.ts`)
  - `src/hooks/` — `useProgress` and `useMetadataEvents` (SSE hook with safe reconnects)
  - `src/components/` — reusable primitives (`Modal`, `DurationInput`, `ProgressBar`, `Toast`)
  - `src/features/auth/` — `AuthContext`, `AuthPage`
  - `src/features/library/` — `Dashboard`, `ProgressCard` (inline live switch preview + SSE shimmer), `AddBookModal` (Search / By ISBN / Manual), `AddAudiobookModal`, `EditBookModal`
- **`book_metadata_service/`** — Python 3.12 async RabbitMQ consumer (`consumer.py`, `events.py`, `providers/openlibrary.py`, `providers/google_books.py`, `providers/audnexus.py`, `tests/test_consumer.py`). Pure event worker (no HTTP server).
- **`.github/workflows/`** — `ci.yml` (Go race tests, Python unit tests, Web typecheck/build) + `homeserver.yml` (on push to `main`: multi-arch images to GHCR, then triggers a redeploy in the homeserver repo).

## Domain Model & Core Invariants

1. **Shared Catalog, User-Specific Progress**:
   - `books` (`id`, `isbn` nullable unique, `title`, `author`, `total_pages`, `cover_url`, `metadata_status`) and `audiobooks` (`id`, `asin` nullable unique, `title`, `author`, `narrator`, `total_length`, `cover_url`, `chapters`, `metadata_status`) are shared across users.
   - `progress` (`id`, `user_id`, `book_id`, `audiobook_id`, `book_page`, `audiobook_time`) is user-owned; all read/update/delete handlers enforce `user_id` ownership.
   - ISBN sanitization preserves digits and uppercase trailing `X` for ISBN-10 (`catalog.SanitizeISBN` / `web/src/utils/conversion.ts`).
2. **Symmetric Cross-Format Conversion** (`api/internal/progress/conversion.go`):
   - Page → Timestamp: `proportion = (page - 1) / (totalPages - 1)`, `timestamp = round(proportion * totalLength)`
   - Timestamp → Page: `page = round((time / totalLength) * (totalPages - 1) + 1)`
   - Using `(totalPages - 1)` guarantees Page 1 ↔ `00:00:00` and Last Page ↔ `totalLength`. Keep `web/src/utils/conversion.ts` (live preview) aligned with `api/internal/progress/conversion.go` (authoritative).
3. **Database Migrations & Orphan Cleanup**:
   - `api/internal/platform/db/migrate.go` embeds `migrations/*.sql` and tracks applied files in `schema_migrations`.
   - Orphaned books/audiobooks are cleaned up in `progress.Service.Delete` so Redis cache invalidation always runs alongside DB deletion.
4. **Event Contracts** (keep Go `api/internal/catalog/model.go` and Python `book_metadata_service/events.py` in sync):
   - Exchange: `book_events` (`topic`, durable); DLX: `book_events.dlx`
   - `book.created`: `{ book_id, isbn, created_at }`
   - `book.metadata_fetched`: `{ book_id, isbn, title, total_pages, author?, publisher?, cover_url?, success, error? }`
   - `audiobook.created`: `{ audiobook_id, asin, created_at }`
   - `audiobook.metadata_fetched`: `{ audiobook_id, asin, title?, author?, narrator?, cover_url?, runtime_length_sec?, chapters?, success, error? }`

## Key API Endpoints

- **Public**: `GET /health`, `POST /auth/register`, `POST /auth/login`, `POST /auth/demo`
- **SSE**: `GET /events?token=<jwt>`
- **Protected (`Authorization: Bearer <jwt>`)**:
  - `GET /auth/me`
  - `/books` (`GET`, `GET /:id`, `POST`, `PUT /:id`, `DELETE /:id`, `GET /search?q=...`, `GET /search/external?q=...`)
  - `/audiobooks` (`GET`, `GET /:id`, `POST`, `PUT /:id`, `DELETE /:id`, `GET /search?q=...`, `GET /search/external?q=...`)
  - `/progress` (`GET`, `GET /enriched`, `GET /:id`, `POST`, `PATCH /:id/page`, `PATCH /:id/time`, `PATCH /:id/book`, `PATCH /:id/audiobook`, `DELETE /:id`)

## Development & Testing Commands

```bash
# Start full local stack
make up               # or: docker compose up -d

# Run all tests & checks
make test             # Go -race tests, Python unit tests, frontend typecheck

# Individual checks
cd api && go test -v -race ./...
cd book_metadata_service && PYTHONPATH=. python3 -m unittest discover -s tests -v
cd web && bun run typecheck && bun run build

# Debug API with Delve
make debug
```

## Next Planned Step

- **Terraform Phase 1 (`infra/`)** — Codify the existing AWS setup at ~$0 extra cost:
  - Remote S3 state backend with native lockfile (`use_lockfile = true`)
  - Security Groups (lock down public RabbitMQ port `15672`)
  - ECR repositories (`book_boy`, `book-boy-web`, `book-metadata-service`) + image lifecycle policies
  - GitHub Actions OIDC provider + least-privilege deploy IAM role (replacing static AWS access keys)
  - `terraform import` existing EC2 Graviton instance + Elastic IP + DNS
- **Follow-ups**: Zero-SSH deploys via AWS SSM Run Command + SSM Parameter Store (`SecureString`), then structured logging (`log/slog`) + Prometheus/Grafana observability.

## Guidelines for Agents

- **Verify before assuming**: Always check the actual Go/TS/Python code and compose files rather than relying on historical comments or old docs.
- **Keep cross-service contracts aligned**: Changes to RabbitMQ payloads, SSE event names, or API response shapes must be coordinated across `api/`, `book_metadata_service/`, and `web/`.
- **Run verification after edits**: Run Go tests (`go test -race ./...`), Python unit tests, and `bun run typecheck` / `bun run build` after changes.
- **Never commit secrets**: `.env`, `**/bruno/environments/aws.bru`, and `book-boy-ec2-info.txt` are gitignored.
