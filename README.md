# Multilingual Product API Sample Catalog

This repository is a collection of small, independent REST API examples — one per language/stack — implementing the **same** in-memory `Product` CRUD API. They exist as controlled source-code samples for comparing API structures across programming languages: same resource, same endpoints, same status codes, same validation rules, deliberately minimal dependencies.

Each project under its own top-level directory is fully self-contained and runnable on its own — there is no shared runtime dependency or monorepo tooling between them.

## Stacks

| Directory | Language | Framework | Runtime version | Port |
|---|---|---|---|---|
| [`csharp/`](csharp/) | C# | ASP.NET Core Minimal API | .NET 8 (LTS) | 5001 |
| [`java/`](java/) | Java | Spring Boot (web only) | Java 21 (LTS), Spring Boot 3.3.x | 5002 |
| [`rust/`](rust/) | Rust | Axum | Rust stable, edition 2024 | 5003 |
| [`go/`](go/) | Go | stdlib `net/http` | Go 1.22+ | 5004 |
| [`python/`](python/) | Python | FastAPI | Python 3.11+ | 5005 |
| [`nodejs/`](nodejs/) | Node.js | Express (JavaScript) | Node.js 20+ LTS | 5006 |

## Run each project

| Stack | Install | Run |
|---|---|---|
| csharp | `dotnet restore` | `dotnet run` |
| java | `mvn -q dependency:resolve` | `mvn spring-boot:run` |
| rust | `cargo build` | `cargo run` |
| go | `go mod download` | `go run .` |
| python | `pip install -r requirements.txt` (inside a venv) | `uvicorn app.main:app --port 5005` |
| nodejs | `npm install` | `npm start` |

## Test each project

| Stack | Command |
|---|---|
| csharp | `dotnet test` |
| java | `mvn test` |
| rust | `cargo test` |
| go | `go test ./...` |
| python | `pytest` |
| nodejs | `npm test` |

Every project's test suite covers the same seven cases: health check, list, create + fetch, unknown-id 404, invalid-input 400, and delete.

## OpenAPI / Swagger

| Stack | OpenAPI JSON | Swagger UI |
|---|---|---|
| csharp | `http://localhost:5001/openapi.json` | `http://localhost:5001/swagger` |
| java | `http://localhost:5002/openapi.json` | `http://localhost:5002/swagger` |
| rust | `http://localhost:5003/openapi.json` | `http://localhost:5003/swagger` |
| go | `http://localhost:5004/openapi.json` | `http://localhost:5004/swagger` |
| python | `http://localhost:5005/openapi.json` | `http://localhost:5005/swagger` |
| nodejs | `http://localhost:5006/openapi.json` | `http://localhost:5006/swagger` |

All six stacks expose both paths at identical relative routes. Five of the six (all except Go) generate the OpenAPI document automatically from the route/handler declarations. The Go example — stdlib-only by design — serves a small hand-written OpenAPI JSON document, and its Swagger UI page is the one place in this repository that loads assets from a CDN (`unpkg.com`) rather than a bundled dependency; see [`go/README.md`](go/README.md) for details.

## Shared endpoint contract

Every project implements exactly these endpoints, with identical JSON field names and status codes:

```
GET    /products        -> 200
GET    /products/{id}   -> 200 | 404
POST   /products        -> 201 (Location header set), 400 on invalid input
PUT    /products/{id}   -> 200 | 404, 400 on invalid input
DELETE /products/{id}   -> 204 | 404
GET    /health           -> 200 {"status":"ok"}
```

### Product resource

```json
{
  "id": 1,
  "name": "Example Product",
  "description": "Simple in-memory product",
  "price": 10.5
}
```

### Validation

- `name` is required and cannot be empty or whitespace.
- `price` cannot be negative.
- Invalid input returns `400 Bad Request` in every stack.

## Storage

All six projects store products **only in memory** (a map/dictionary keyed by integer ID, guarded by a mutex/lock where the language needs one for concurrent access). Each is seeded with 2 sample products at startup so `GET /products` returns useful data immediately. **Restarting any project clears its data** — there is no database, ORM, or external storage anywhere in this repository.

## Implementation differences between stacks

- **Go** has no web framework and no OpenAPI generator library, per its stdlib-only constraint — its `/openapi.json` is a hand-written spec, and its Swagger UI page pulls JS/CSS from a CDN instead of a bundled package (documented in `go/README.md`).
- **C#** exposes the OpenAPI document through a small explicit handler backed by Swashbuckle's `ISwaggerProvider` (rather than Swashbuckle's own routing middleware) so the JSON is reachable at the exact contract path `/openapi.json`; documented in `csharp/README.md`.
- **Rust** uses edition 2024 (the current Rust default) rather than 2021.
- **Node.js** uses plain JavaScript (CommonJS) rather than TypeScript, to keep the dependency/setup footprint minimal.
- Every other behavioral aspect (paths, field names, status codes, validation rules, in-memory storage, ID generation) is identical across all six stacks.
