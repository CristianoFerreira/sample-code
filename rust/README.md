# Rust — Product API (Axum)

A minimal, in-memory Product CRUD API built with Axum.

## Prerequisites

- Rust stable (edition 2024), via `rustup` or Homebrew

## Restore

```bash
cargo build
```

## Run

```bash
cargo run
```

The API listens on `http://localhost:5003`.

## Test

```bash
cargo test
```

## API base URL

`http://localhost:5003`

## OpenAPI / Swagger

- OpenAPI JSON: `http://localhost:5003/openapi.json`
- Swagger UI: `http://localhost:5003/swagger`

Generated via `utoipa` (`#[utoipa::path]` annotations on each handler) and served with `utoipa-swagger-ui` — no hand-written spec, and Swagger UI assets are bundled by the crate (no CDN dependency).

## Notes

- Storage is a single in-memory `HashMap<u32, Product>` guarded by a `std::sync::Mutex`, inside `ProductStore` (`src/store.rs`), seeded with 2 sample products at startup.
- IDs are generated with a simple incrementing counter under the same mutex.
- Validation (`name` required, `price >= 0`) lives in `ProductRequest::validate` (`src/models.rs`).
- Routing/handlers are in `src/routes.rs`; the app is assembled in `src/lib.rs` and started from `src/main.rs`.
