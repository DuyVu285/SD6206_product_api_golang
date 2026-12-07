# Assignment 2: Product Management API

A standalone REST API built with Go, Gin, PostgreSQL, `pgxpool`, and parameterized SQL. It implements CRUD operations, input validation, keyword search, consistent JSON errors, and graceful shutdown.

## Quick start

Requirements: Docker with the Compose plugin.

```bash
docker compose up --build -d
docker compose ps
curl http://localhost:8080/healthz
```

The first PostgreSQL startup runs [`migrations/001_create_products_table.sql`](migrations/001_create_products_table.sql). If the named volume already exists and the migration changed, recreate the development database with `docker compose down -v` and start it again. That command deletes local database data.

## API

| Method | Path | Result |
| --- | --- | --- |
| `POST` | `/products` | `201` and the created product |
| `GET` | `/products` | `200` and all products ordered by ID |
| `GET` | `/products?keyword=keyboard` | `200` and name/description matches |
| `GET` | `/products/:id` | `200` or `404` |
| `PUT` | `/products/:id` | `200` and the updated product |
| `DELETE` | `/products/:id` | `200` with the assignment success message |

Names are trimmed and need at least three characters. Price must be positive. Quantity is required and may be zero, but not negative. Description is optional. Unknown JSON fields are rejected.

### CRUD walkthrough

```bash
curl -i -X POST http://localhost:8080/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Mechanical keyboard","description":"Hot-swappable keyboard","price":89.90,"quantity":10}'

curl -i http://localhost:8080/products
curl -i 'http://localhost:8080/products?keyword=keyboard'
curl -i http://localhost:8080/products/1

curl -i -X PUT http://localhost:8080/products/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Mechanical keyboard","description":"Updated description","price":79.90,"quantity":0}'

curl -i -X DELETE http://localhost:8080/products/1
curl -i http://localhost:8080/products/1
```

The same requests are available in [`postman/Product-API.postman_collection.json`](postman/Product-API.postman_collection.json).

Inspect timestamp behavior directly:

```bash
docker compose exec postgres psql -U product_user -d products \
  -c 'SELECT id, name, price, quantity, created_at, updated_at FROM products ORDER BY id;'
```

## Tests

The host does not need Go installed:

```bash
make test
```

For a host Go installation, run `go test ./...`. Unit tests cover validation, normalization, zero quantity, strict JSON, status codes, not-found behavior, and unexpected server errors. The Compose walkthrough is the integration test against PostgreSQL.

## Configuration

| Variable | Required | Default |
| --- | --- | --- |
| `DATABASE_URL` | Yes | none |
| `APP_PORT` | No | `8080` |

Copy `.env.example` only when running the API outside Compose. Never commit real credentials.

## Project structure

```text
cmd/api/                 application entry point
internal/config/         environment configuration
internal/handlers/       HTTP decoding and response codes
internal/models/         API and persistence models
internal/repositories/   pgx repository and parameterized SQL
internal/routes/         Gin route registration
internal/services/       validation and business rules
migrations/              PostgreSQL schema
postman/                 importable request collection
outputs/                 evidence checklist
```

## Common errors

- `DATABASE_URL is required`: configure the variable or use Compose.
- `connection refused`: wait for PostgreSQL health checks, then inspect `docker compose logs postgres`.
- `address already in use`: stop the process using port 8080 or change the host mapping in `compose.yaml`.
- Old schema after changing SQL: remove the development volume with `docker compose down -v`, understanding that local rows will be deleted.
