# Lockbox

> Enterprise-grade security for notes you'll never read again.

A small, multi-user REST API built with Go, Gin, PostgreSQL and JWT authentication. This is a local development and interview exercise, not a production security product.

## Quick start

Install Git and Docker Desktop (with Docker Compose), then:

```sh
git clone https://github.com/keyurck7/lockbox.git
cd lockbox
docker compose up --build -d
```

Open http://localhost:8095/health. Expected response: `{"status":"ok"}`.

If the default host port 8095 is unavailable, set LOCKBOX_PORT to another free port in .env or your shell and use that port in your requests. For smoke tests with a non-default port, set API_URL accordingly.

The database is private to the Compose network. The API is bound to localhost. Compose waits for PostgreSQL, and the API initializes its schema automatically. Notes persist in a named volume.

For future updates:

```sh
git pull --ff-only
docker compose up --build -d
```

Use `docker compose logs -f api` to see server logs, and `docker compose down` to stop the stack without deleting data.

## Authentication

The default signing secret is deliberately public and is for local demo use only. Never expose this configuration to the internet or store sensitive information in it. For supplied external JWTs, copy `.env.example` to `.env`, replace JWT_SECRET with the corresponding signing secret privately, then run `docker compose up --build -d`. Do not commit .env or real credentials.

Requests use `Authorization: Bearer <JWT>`. The middleware verifies HS256 and reads the signed subject (`sub`). Tokens without expiration are accepted for the exercise; an expired token is rejected if expiration is present.

## Endpoints

| Method | Path | Success | Purpose |
| --- | --- | --- | --- |
| GET | /health | 200 | Health check |
| POST | /notes | 201 | Create a note |
| GET | /notes | 200 | List own notes |
| GET | /notes/:id | 200 | Get own note |
| PUT | /notes/:id | 200 | Replace title and content |
| DELETE | /notes/:id | 204 | Delete own note |

All note endpoints require a valid token. Invalid input returns 400, invalid authentication returns 401, and missing or other users' notes return 404.

### Example (Windows PowerShell)

Requires Python 3 for the local token helper; Docker is sufficient to run the API.

```powershell
$tokens = python scripts/smoke_test.py --tokens | ConvertFrom-Json
$alice = @{ Authorization = "Bearer $($tokens.alice)" }
$bob = @{ Authorization = "Bearer $($tokens.bob)" }
$note = Invoke-RestMethod -Method Post -Uri http://localhost:8095/notes -Headers $alice -ContentType 'application/json' -Body (@{title='My note';content='Private'} | ConvertTo-Json)
Invoke-RestMethod -Uri http://localhost:8095/notes -Headers $alice
Invoke-RestMethod -Uri "http://localhost:8095/notes/$($note.id)" -Headers $bob
```

The last request should return 404. The helper generates tokens from the same local configuration as Compose; it is not an API login endpoint.

## Tests

```sh
python scripts/smoke_test.py
```

Runs HTTP tests against the live stack, including unauthorized requests, CRUD and cross-user read/update/delete denial. Test notes are cleaned up.

With Go 1.25 or newer installed:

```sh
go mod tidy
go test ./...
go vet ./...
```

The Docker builder uses Go 1.25 and downloads dependencies using the committed go.mod and go.sum. Keep these files synchronized and commit both whenever dependencies change. If a build fails after changing the signing secret, the old container may still use the previous secret; rebuild successfully before rerunning smoke tests.

## Architecture

```mermaid
flowchart TD
    A[HTTP client] --> B[Gin router]
    B --> C[JWT middleware]
    C --> D[Note handlers]
    D --> E[Repository interface]
    E --> F[PostgreSQL]
```

- cmd/api: configuration, database connection and HTTP server
- internal/middleware: JWT signature and subject validation
- internal/handlers: request validation, HTTP status codes and responses
- internal/models: data model and input validation
- internal/repository: parameterized SQL and schema

Each SQL query is scoped to the verified owner. Reads, updates and deletes match both ID and owner_id; the client cannot supply an owner. No user registration is necessary because identity is provided by signed tokens.

Inspired by the architecture of [Go-Gin-Postgres-Todo-REST-API](https://github.com/ArnaCode/Go-Gin-Postgres-Todo-REST-API); independently implemented with AI assistance. Future work: production identity provider, expiring tokens, TLS, versioned migrations, pagination, rate limiting, secret management and encryption at rest where required.

MIT License.
