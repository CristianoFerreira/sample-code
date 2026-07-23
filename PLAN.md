# Implementation Plan — Multilingual Product CRUD API Catalog

## Phase 1 findings

- Repository is empty and not a git repository.
- Toolchains present at start: .NET SDK 10.0.202 (also 8/9), Python 3.14.4, Node 25.9.0 / npm 11.12.1.
- Missing at start: Java (unlinked, found via `brew --prefix openjdk@21`), Maven, Gradle, Go, Rust/Cargo.
- User approved `brew install go rust maven` to enable real compilation/test validation for all six stacks (installation running in background).
- No naming conflicts, no existing docs/config to preserve.

## 1. Root directory structure

```
/
├── README.md
├── PLAN.md                 (this file, may be removed after delivery if unwanted)
├── csharp/
├── java/
├── rust/
├── go/
├── python/
└── nodejs/
```

## 2–4. Language, framework, runtime version, dependencies per stack

| Stack | Language/Framework | Runtime version | Dependencies |
|---|---|---|---|
| csharp | ASP.NET Core Minimal API | .NET 8 LTS (`net8.0`) | `Microsoft.AspNetCore.OpenApi` (built-in OpenAPI); xUnit + `Microsoft.AspNetCore.Mvc.Testing` for tests (built into SDK templates) |
| java | Spring Boot (web + springdoc OpenAPI only) | Java 21 LTS, Spring Boot 3.3.x | `spring-boot-starter-web`, `springdoc-openapi-starter-webmvc-ui`, `spring-boot-starter-test` (JUnit5 + MockMvc) — Maven build |
| rust | Axum | Rust stable (edition 2021) | `axum`, `tokio` (rt-multi-thread macro), `serde`/`serde_json`, `utoipa` + `utoipa-swagger-ui` for OpenAPI; dev-dep none extra (tests via `#[tokio::test]` + `axum::body`/`tower::ServiceExt`) |
| go | net/http (stdlib) + `net/http.ServeMux` (Go 1.22+ pattern routing) | Go 1.22+ | none beyond stdlib; OpenAPI spec hand-served as static JSON (documented limitation) — tests via stdlib `testing` + `net/http/httptest` |
| python | FastAPI | Python 3.12/3.14 compatible | `fastapi`, `uvicorn[standard]`; dev: `pytest`, `httpx` (for `TestClient`) |
| nodejs | Express (JavaScript, not TS — keeps setup minimal) | Node.js 20+ LTS target | `express`, `swagger-ui-express`, `swagger-jsdoc`; dev: `jest`, `supertest` |

Rationale for Go's router: Go 1.22 stdlib `http.ServeMux` now supports `{id}` path parameters and method matching natively, so no external router dependency is needed — stays fully stdlib per the guidance.

Rationale for Node: Express chosen over Fastify — marginally more universally recognized, and `swagger-ui-express` + `swagger-jsdoc` integration is simple and well-known. Plain JS keeps the dependency count minimal (no TS build step).

## 5. CRUD resource

`Product { id: int, name: string, description: string, price: number }`, per the shared contract. One in-memory store per project, seeded with 2 sample products, incremental integer ID.

## 6. Shared endpoint contract

```
GET    /products        -> 200, list
GET    /products/{id}   -> 200 | 404
POST   /products         -> 201 (Location header where supported), 400 on invalid input
PUT    /products/{id}   -> 200 | 404, 400 on invalid input
DELETE /products/{id}   -> 204 | 404
GET    /health           -> 200 {"status":"ok"}
```
Validation: `name` required/non-blank, `price` >= 0 → else 400.

## 7. Expected files per project

**csharp/** — `Program.cs`, `Product.cs` (record + request DTO), `ProductStore.cs`, `csharp.csproj`, `README.md`, `tests/csharp.Tests/` (`ProductApiTests.cs`, `.csproj`).

**java/** — Maven layout: `pom.xml`, `src/main/java/.../Application.java`, `.../Product.java`, `.../ProductRequest.java`, `.../ProductController.java`, `.../ProductStore.java`, `src/test/java/.../ProductApiTests.java`, `README.md`.

**rust/** — `Cargo.toml`, `src/main.rs`, `src/models.rs`, `src/store.rs`, `src/routes.rs`, `tests/api_tests.rs`, `README.md`.

**go/** — `go.mod`, `main.go`, `product.go`, `store.go`, `handlers.go`, `main_test.go`, `README.md`.

**python/** — `requirements.txt`, `app/main.py`, `app/models.py`, `app/store.py`, `tests/test_api.py`, `README.md`.

**nodejs/** — `package.json`, `src/server.js`, `src/models.js` (or `product.js`), `src/store.js`, `src/routes.js`, `src/openapi.js`, `tests/api.test.js`, `README.md`.

## 8. Commands per project (summary; full detail in each README)

| Stack | Restore | Run | Test |
|---|---|---|---|
| csharp | `dotnet restore` | `dotnet run` | `dotnet test` |
| java | `mvn -q package` (or just `mvn test`) | `mvn spring-boot:run` | `mvn test` |
| rust | `cargo build` | `cargo run` | `cargo test` |
| go | `go build ./...` | `go run .` | `go test ./...` |
| python | `pip install -r requirements.txt` | `uvicorn app.main:app --port 5005` | `pytest` |
| nodejs | `npm install` | `npm start` | `npm test` |

## 9. Unavoidable stack-specific differences

- Go: no framework-generated OpenAPI; a hand-written static `openapi.json` served at `/openapi.json`, and `/swagger` will serve a minimal static HTML page loading Swagger UI via CDN-free vendored... actually simplest: serve a small embedded Swagger UI HTML that points at `/openapi.json` using the swagger-ui CDN link (documented as the one place a CDN reference is used, since bundling a full asset tree isn't reasonable for a stdlib-only example). This will be called out explicitly in go/README.md.
- Rust: `utoipa-swagger-ui` bundles Swagger UI assets, so `/swagger` and `/openapi.json`(`/api-docs/openapi.json` internally, aliased) work natively without CDN.
- Java/Python/C#/Node: framework-native OpenAPI + Swagger UI, minimal config.
- POST Location header: fully supported in C#, Java, Node, Python; Rust/Go will set it manually (trivial, one line).

## 10. Validation strategy

For each stack, in order: restore deps → build/compile → run automated tests → start server → curl `/health`, full CRUD sequence (create, get, list, update, delete, 404, 400 case) → curl `/openapi.json` and confirm valid JSON → stop server. Record actual pass/fail; do not claim success without execution. Final cross-stack review checks path/field/status-code parity across all six.

## Implementation order

C# → Java → Rust → Go → Python → Node.js → root README → cross-stack review → final report.
