# Lockbox

> Enterprise-grade security for notes you'll never read again.

A small JWT-protected REST API with Go, Gin, PostgreSQL and a browser workspace. A local interview exercise, not a production identity provider.

## Run

Install Git and Docker Desktop. Clone once:

```sh
git clone https://github.com/keyurck7/lockbox.git
cd lockbox
docker compose up --build -d
```

Open http://localhost:8095/ for the workspace or /health for API status.

Compose starts PostgreSQL, waits for its health check and starts the API. The API initializes the schema; the named volume preserves notes. For unchanged code, use `docker compose up -d`; for source changes, use `docker compose up --build -d`. The builder reuses the dependency layer and Go compilation cache. Documentation and Postman files are excluded from the build context.

Use `docker compose logs -f api` to debug startup, and `docker compose down` to stop without deleting data. Do not use `down -v` unless you intend to erase the database.

## Configuration and login

Copy .env.example to .env only when needed. The default credentials are public, local-demo values. To use the supplied challenge JWTs, privately set JWT_SECRET to the corresponding signing secret. Never commit .env or real credentials. Keep the existing POSTGRES_PASSWORD consistent with the database volume. LOCKBOX_PORT defaults to 8095.

Alice (user-1) and Bob (user-2) are pre-registered in middleware/auth.go. Both Postman and the browser use the same HS256 verifier and signed subject. The browser remembers the verified token in an HttpOnly, SameSite=Strict cookie for up to eight hours. Sign out before switching users. Logout clears the cookie; it does not revoke the original JWT.

For local demonstration tokens, run `python scripts/smoke_test.py --tokens`. Paste only the matching token, not the signing secret or the full JSON output. Use the original challenge tokens for acceptance testing.

## REST API

| Method | Path | Success |
| --- | --- | --- |
| GET | /health | 200 |
| POST | /auth/login | 200 |
| GET | /auth/me | 200 |
| POST | /auth/logout | 204 |
| POST | /notes | 201 |
| GET | /notes | 200 |
| GET | /notes/:id | 200 |
| PUT | /notes/:id | 200 |
| DELETE | /notes/:id | 204 |

Notes require a verified JWT via Authorization: Bearer or the browser cookie. Login requires a bearer token. Login, logout and cookie-authenticated writes require X-Lockbox-Request: 1. Explicit invalid authorization never falls back to the cookie. Invalid input is 400; invalid authentication is 401; missing or foreign notes are 404. The title must contain 1–200 characters; content may contain up to 10,000 characters.

## Architecture and extension

```text
cmd/api/main.go             startup, configuration, database, HTTP server
internal/handlers/api.go   shared router, deadlines, JSON, error responses
internal/handlers/notes.go note routes and CRUD
internal/handlers/session.go browser login and logout
internal/middleware/auth.go verified identity
internal/models/note.go    model and validation
internal/repository/notes.go database interface and parameterized SQL
internal/repository/schema.sql database schema and index
internal/handlers/web/     HTML, CSS and JavaScript embedded in the binary
```

Request flow: client → router → JWT middleware → resource handler → repository → PostgreSQL.

To add a resource (e.g. tasks or projects), define its model and validation, implement its repository and schema, add its handlers, then register its routes on the protected group in api.go. Reuse shared JSON decoding, request deadlines, responses and JWT identity. Update tests and Postman. Do not add a generic CRUD engine or service layer until real business requirements justify it.

Every note query is scoped by the signed owner ID; the client cannot set ownership. Input decoding rejects unknown fields, oversized bodies and trailing JSON. The repository interface keeps handlers independent of PostgreSQL implementation details.

## Test and demonstrate

With Go 1.25 installed:

```sh
go test ./...
go vet ./...
python scripts/smoke_test.py
```

The Python smoke test needs the running stack, exercises 21 HTTP checks and removes its test notes. Set API_URL if you changed the port. No extra Python dependencies are required.

For Postman, import postman/Lockbox.postman_collection.json, set base_url and the private local alice_token/bob_token values, clear any Postman cookies and run the 19 requests in order. Create requests capture note IDs; final requests clean up. Expected 401/404 responses are security test successes.

The browser focuses on note management; Postman provides HTTP inspection. No separate frontend build, account database or password signup is required. Old experimental account tables are not accessed or deleted.

## Future scope

Production deployment requires HTTPS, private signing keys, short-lived JWTs, token revocation, rate limits, pagination and versioned migrations. Add universal signup or an external OIDC identity provider when needed. No production security or load-capacity claim is made.

Architectural inspiration: [Go-Gin-Postgres-Todo-REST-API](https://github.com/ArnaCode/Go-Gin-Postgres-Todo-REST-API). Independently implemented with AI assistance. MIT License.
