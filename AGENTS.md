# AGENTS.md

## Project Overview

This repository contains a React/Vite frontend and a Go Product Service. The canonical backend is `services/product-service/`. The older `backend/` tree is legacy and must not receive new features unless explicitly requested.

## Repository Architecture

- Canonical backend: `services/product-service/`
- Legacy backend: `backend/`
- Frontend: `frontend/` (React and Vite)
- Edge proxy and frontend container: `infrastructure/nginx/` (Nginx)
- The Product Service is a layered Go HTTP service using Gin, GORM, PostgreSQL, and optional Redis caching.
- The service exposes REST endpoints under `/api/v1/products` and health endpoints under `/health`, `/health/live`, and `/health/ready`.
- SQL migration files are located in `services/product-service/migrations/`. Do not assume migrations are automatically applied during normal service startup; document and verify the migration procedure for any schema change.
- Docker Compose definitions exist at `services/product-service/docker-compose.yml`, `backend/docker-compose.yml`, and the repository root as `docker-compose.product.yml`. They differ in services and build contexts. Inspect the selected file and validate its paths before relying on it.

## Current Technologies

- Backend: Go, Gin, GORM
- Persistent storage: PostgreSQL
- Cache: Redis, optional for Product Service operation
- Frontend: React and Vite
- Reverse proxy and static frontend serving: Nginx
- Local/container development: Docker Compose

## Target Architecture (Not Yet Implemented)

The following are future targets, not current repository capabilities. Do not describe or add them as implemented without an approved implementation:

- Kafka and event-driven communication
- gRPC
- Kong API Gateway
- Kubernetes deployment
- Prometheus and Grafana monitoring
- OpenTelemetry tracing

## Development Rules

1. All new backend development must use `services/product-service/`.
2. Do not add new features to `backend/` unless explicitly requested.
3. Do not delete, rename, or migrate legacy code without explicit approval.
4. Preserve existing API contracts unless explicitly requested otherwise.
5. Use request/response DTOs and validate incoming requests; do not bind untrusted request bodies directly to persistence models when a DTO is appropriate.
6. Return safe, stable error responses. Never expose internal errors, database details, or credentials to clients; log diagnostic details on the server.
7. Document the SQL migration procedure for every schema change, including how migrations are applied and any required rollback considerations.
8. Keep unit tests separate from integration tests and make their requirements clear.
9. Integration tests must use an explicitly configured, dedicated test database. Verify the database identity before any operation that changes test data.
10. Never truncate or otherwise modify production databases from tests or development tooling.
11. Never commit real credentials. Use environment variables and provide safe example configuration where needed.
12. Do not delete Docker volumes or databases unless explicitly approved.
13. Review and explain the proposed changes and affected files before implementation when the user requests review first or when a change has significant architectural impact.
14. Run tests relevant to the modified components and report the exact results. Do not claim tests passed unless they were run successfully.
15. Keep Go code formatted with `gofmt`; avoid unnecessary dependencies and unrelated changes.
16. Maintain backward compatibility unless explicitly requested otherwise.
17. Implement authentication and authorization for protected endpoints. Never assume that an API is safe merely because it is behind a reverse proxy.
18. Use versioned SQL migrations for database schema changes. Do not rely on GORM AutoMigrate as a replacement for reviewed production migrations.
19. Review `git diff` and `git status` before committing. Never create a Git commit unless explicitly requested.

## Before Making Changes

1. Inspect the relevant code and configuration in `services/product-service/`.
2. Check whether a similarly named implementation exists in legacy `backend/`; do not update it unless requested.
3. Identify the API, database, cache, and deployment effects of the proposed change.
4. For schema changes, identify the SQL migration and documented application procedure.
5. For Compose changes, inspect path resolution relative to that Compose file and validate the resulting configuration.
6. Make changes only within the requested scope. Ask for approval before destructive operations or major architectural changes.

## Testing and Verification

- Run `gofmt` on modified Go files.
- Run the relevant Go unit tests for modified components.
- Run integration tests only when their required dependencies and dedicated test database are explicitly configured.
- `go test ./...` may include tests that require PostgreSQL and a `.env` configuration; check those prerequisites before running the full suite.
- When modifying a Compose file, run `docker compose -f <file> config` for that exact file and report any missing environment values or invalid build paths.
- Report test and configuration results honestly, including tests that could not run.

## Safety

- Never delete databases or Docker volumes without explicit approval.
- Never run destructive migration commands without explicit approval.
- Never expose environment secrets in logs, responses, or reports.
- Do not modify production infrastructure without explicit approval.

## Language and Communication Rules

1. Use Thai (ภาษาไทย) as the default language for all communication with the user.
2. Write explanations, analysis, recommendations, implementation plans, and progress reports in Thai.
3. Write code comments in English unless the user explicitly requests Thai.
4. Keep programming languages, technical terms, framework names, file paths, commands, API names, and configuration keys in their original English form.
5. Explain complex technical concepts in Thai with practical examples when appropriate.
6. When reporting errors, explain the cause and possible solutions in Thai.
7. When presenting implementation plans, use clear step-by-step instructions in Thai.
8. When modifying files, summarize the changes in Thai and identify the affected files.
9. Do not translate code, variable names, function names, package names, or technical identifiers into Thai.
10. Always respond in Thai unless the user explicitly requests another language.