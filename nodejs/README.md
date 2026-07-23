# Node.js — Product API (Express)

A minimal, in-memory Product CRUD API built with Express (plain JavaScript, CommonJS).

## Prerequisites

- Node.js 20+ LTS

## Install

```bash
npm install
```

## Run

```bash
npm start
```

The API listens on `http://localhost:5006`.

## Test

```bash
npm test
```

## API base URL

`http://localhost:5006`

## OpenAPI / Swagger

- OpenAPI JSON: `http://localhost:5006/openapi.json`
- Swagger UI: `http://localhost:5006/swagger`

Generated via `swagger-jsdoc` (from `@openapi` JSDoc comments in `src/routes.js`) and served with `swagger-ui-express` — no hand-written spec.

## Notes

- Storage is a single in-memory `Map<number, Product>` inside `ProductStore` (`src/store.js`), seeded with 2 sample products at startup.
- IDs are generated with a simple incrementing counter.
- Validation (`name` required, `price >= 0`) is explicit in `validateProductRequest` (`src/models.js`).
- No ORM, no DI container, no NestJS — a single Express router talks directly to the in-memory store. Plain JavaScript is used (no TypeScript build step) to keep the setup minimal.
