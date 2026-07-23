# Java — Product API (Spring Boot)

A minimal, in-memory Product CRUD API built with Spring Boot (web starter only — no Spring Data, no JPA).

## Prerequisites

- Java 21 (LTS)
- Maven 3.9+

## Restore

```bash
mvn -q dependency:resolve
```

## Run

```bash
mvn spring-boot:run
```

The API listens on `http://localhost:5002`.

## Test

```bash
mvn test
```

## API base URL

`http://localhost:5002`

## OpenAPI / Swagger

- OpenAPI JSON: `http://localhost:5002/openapi.json`
- Swagger UI: `http://localhost:5002/swagger`

Generated via `springdoc-openapi-starter-webmvc-ui`, configured through `application.properties` — no hand-written spec.

## Notes

- Storage is a single in-memory `ConcurrentHashMap<Integer, Product>` inside `ProductStore`, seeded with 2 sample products at startup.
- IDs are generated with an `AtomicInteger`.
- Validation (`name` required, `price >= 0`) is explicit inline in `ProductController`.
- No Spring Data, no JPA/Hibernate, no repository or service abstraction layers — a single controller talks directly to the in-memory store.
