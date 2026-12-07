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

Open http://localhost:8095/ for the browser workspace, or http://localhost:8095/health for the API health check. Expected health response: `{"status":"ok"}`.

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

API clients use `Authorization: Bearer <JWT>`. Browser requests use the same verified JWT via an HttpOnly cookie. The middleware verifies HS256, reads the signed subject (`sub`) and accepts the two pre-registered users, Alice (`user-1`) and Bob (`user-2`). Tokens without expiration are accepted for the exercise; an expired token is rejected if expiration is present.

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

## Browser workspace

Open http://localhost:8095/ and select Alice or Bob, the two pre-registered challenge identities. Paste the corresponding JWT once and choose Verify & sign in. The server verifies the token signature and subject, then sets the same token in an HttpOnly, SameSite=Strict cookie. Refreshing or reopening the browser restores the session for up to eight hours. Sign out before switching users, or use separate browser profiles for two simultaneous sessions.

The browser and Postman use the same JWT verification middleware. An explicit Authorization header takes precedence over a cookie, and an invalid header never falls back to the cookie. Browser writes require a custom same-origin header. User selection does not grant access; the signed subject determines the note owner. The browser also checks the expected subject to avoid accidental cross-tab identity switches.

The workspace supports real create, list, update, delete and GET-by-ID calls, plus a client-side search. The inspector shows the last HTTP method, path, status and JSON response without displaying the JWT. HTML, CSS and JavaScript are embedded into the Go executable; no frontend build is required.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | /auth/login | Verify supplied bearer JWT and set browser cookie |
| GET | /auth/me | Return verified user identity |
| POST | /auth/logout | Clear browser cookie |

Login and logout require X-Lockbox-Request: 1. The cookie lifetime is a browser convenience; the original supplied JWT is not revoked or made expiring by logout. Never publish real tokens. This is a localhost demo, not a production identity provider. Future work: universal registration/login, short-lived tokens, server-side revocation, HTTPS and Secure cookies for deployment.

No new tables are needed. Any tables or notes created by the earlier experimental password signup implementation are left untouched but are no longer reachable through that removed login flow.

## Postman

1. Open the Postman desktop app and import `postman/Lockbox.postman_collection.json`.
2. In collection Variables, set the local values of `alice_token` and `bob_token` to the corresponding JWT strings (without the Bearer prefix). The included values are blank; do not share, export or sync real credentials. Use a private local workspace or local secret variables where available.
3. Leave `base_url` at `http://localhost:8095` unless you changed the port. Run without browser session cookies in Postman (clear its cookie jar if needed).
4. Send requests individually in numerical order, or run the collection once in Collection Runner. The create requests automatically save the two note IDs as collection variables.
5. The 19 requests cover health, authentication, user-isolated CRUD, invalid input and owner spoofing. Expected 401 and 404 responses are successful security tests. The final requests delete the demo notes.

If you run an individual request that requires an ID, first run the corresponding create request. If a create request fails, stop and fix it before continuing.

## Tests

```sh
python scripts/smoke_test.py
```

Runs HTTP tests against the live stack, including unauthorized requests, CRUD and cross-user read/update/delete denial. Test notes are cleaned up. Go unit tests also cover JWT browser login, cookie attributes, subject mismatch, CSRF header checks and logout.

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
