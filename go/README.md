# Go — Product API (net/http)

A minimal, in-memory Product CRUD API built with the Go standard library only (`net/http`, Go 1.22+ method-aware `ServeMux` routing).

## Prerequisites

- Go 1.22+

## Restore

```bash
go mod download
```

(No third-party dependencies are actually required — `go.mod` has an empty `require` block.)

## Run

```bash
go run .
```

The API listens on `http://localhost:5004`.

## Test

```bash
go test ./...
```

## API base URL

`http://localhost:5004`

## OpenAPI / Swagger

- OpenAPI JSON: `http://localhost:5004/openapi.json`
- Swagger UI: `http://localhost:5004/swagger`

## Implementation notes / deviations

- **No web framework, no OpenAPI generator.** Per the stdlib-only constraint for this stack, the OpenAPI document (`openapi.go`) is a small hand-written JSON string rather than being generated from route annotations, unlike the other five stacks.
- **Swagger UI loads its JS/CSS from a CDN (`unpkg.com`).** The standard library has no bundled Swagger UI assets and pulling in an asset-bundling dependency was judged disproportionate for this example. This is the one deliberate exception to "no external dependencies" in the whole repository, and it only affects the interactive docs page — `/openapi.json` itself has no external dependency.
- Storage is a single in-memory `map[int]Product` guarded by a `sync.Mutex`, inside `ProductStore` (`store.go`), seeded with 2 sample products at startup.
- IDs are generated with a simple incrementing counter under the same mutex.
- Validation (`name` required, `price >= 0`) lives in `ProductRequest.validate` (`product.go`).
- Routing is defined in `main.go` via `http.ServeMux`'s Go 1.22+ `"METHOD /path/{param}"` patterns — no router library.
