# Assignment 2: Product Management API

A standalone REST API built with Go, Gin, PostgreSQL, `pgxpool`, and parameterized SQL. It implements CRUD operations, input validation, keyword search, consistent JSON errors, and graceful shutdown.

## Quick start

Requirements: Docker with the Compose plugin.

```bash
docker compose up --build -d
docker compose ps
curl -f http://localhost:8080/healthz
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

Names are trimmed and must contain 3–255 characters. Price must be a JSON number between `0.01` and `9999999999.99` in whole cents. Quantity is required and must be a whole number between `0` and `2147483647`. Description is optional. Invalid input and unknown JSON fields return `400`.

### CRUD walkthrough

```bash
curl -i -X POST http://localhost:8080/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Mechanical keyboard","description":"Hot-swappable keyboard","price":89.90,"quantity":10}'
```

Set `PRODUCT_ID` to the `id` returned by the create request.

```bash
PRODUCT_ID=1
curl -i http://localhost:8080/products
curl -i 'http://localhost:8080/products?keyword=keyboard'
curl -i "http://localhost:8080/products/$PRODUCT_ID"

curl -i -X PUT "http://localhost:8080/products/$PRODUCT_ID" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Mechanical keyboard","description":"Updated description","price":79.90,"quantity":0}'
```

To inspect the row and timestamps, run this query after the update and before deleting the product.

```bash
docker compose exec postgres psql -U product_user -d products \
  -c 'SELECT id, name, price, quantity, created_at, updated_at FROM products ORDER BY id;'
```

Delete the product and confirm the follow-up request returns `404`.

```bash
curl -i -X DELETE "http://localhost:8080/products/$PRODUCT_ID"
curl -i "http://localhost:8080/products/$PRODUCT_ID"
```

### Run in Postman

Import the [Postman collection](postman/Product-API.postman_collection.json) and run it in order against the local API. The collection variable `baseUrl` defaults to `http://localhost:8080`. Create saves the returned ID as `productId`, which the detail, update, delete, and post-delete requests reuse. The collection checks the response status and body for each step, including a `400` for an invalid price and a `404` after deleting the demo product.

Stop the stack with `docker compose down`. The database volume is retained.

## Results

The live Docker Compose run verified these outcomes:

- Creating a product with `quantity: 0` returned `201 Created`. Searching for `SWITCHES` found the product by its description.
- Updating the price to `79.90` returned `200 OK`. The PostgreSQL row showed the new price and a later `updated_at`, with the original `created_at` preserved.
- Creating a product with `price: 0.001` returned `400 Bad Request`. Fetching the original product after deletion returned `404 Not Found`.

## CRUD evidence

The screenshot below records one complete Docker Compose walkthrough and provides the visual evidence requested by the assignment.

![Product API CRUD evidence: Docker services, create, list, detail, update, database row, validation, delete, and post-delete 404 responses](outputs/product-api-demo.png)

Individual screenshots:

1. Health check

   ![Product API health check](outputs/health_check.png)

2. Create product

   ![Create a product](outputs/create_product.png)

3. List products

   ![List products](outputs/list_product.png)

4. Search products

   ![Search products](outputs/search_product.png)

5. Get product

   ![Get a product by ID](outputs/get_product.png)

6. Update product

   ![Update a product](outputs/update_product.png)

7. Reject an invalid price

   ![Invalid product price validation](outputs/invalid_price.png)

8. Delete product

   ![Delete a product](outputs/delete_product.png)

9. Verify product was deleted

   ![Verify the deleted product returns 404 Not Found](outputs/verify_product.png)

| Requirement | Evidence in the screenshot |
| --- | --- |
| Application and database running | Docker Compose services and `GET /healthz` |
| Create | `POST /products` returns `201 Created` |
| Read | Product list/search and `GET /products/1` return `200 OK` |
| Update | `PUT /products/1` returns the updated product; the PostgreSQL row confirms the stored values and timestamps |
| Delete | `DELETE /products/1` returns the success message; the next `GET` returns `404 Not Found` |
| Validation | An invalid price returns `400 Bad Request` |

To replace the evidence later in the GitHub web interface, upload a new image to `outputs/product-api-demo.png` with the same filename. To keep multiple screenshots instead, add them under `outputs/` and copy this Markdown line for each image, changing its path and description.

## Tests

The host does not need Go installed:

```bash
make test
```

For a host Go installation, run `go test ./...`. Unit tests cover validation, schema limits, normalization, strict JSON, status codes, and error responses.

With the default `product-api` Compose stack running, run the PostgreSQL integration test using the development database:

```bash
docker run --rm --network product-api_default \
  -e 'PRODUCT_API_TEST_DATABASE_URL=postgres://product_user:product_password@postgres:5432/products?sslmode=disable' \
  -v "$PWD:/src:ro" -w /src golang:1.24-alpine \
  go test ./internal/handlers -run '^TestPostgresCRUD$' -count=1 -v
```

The test creates and deletes its own product and checks exact prices, keyword search, timestamps, and the post-delete `404`.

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
