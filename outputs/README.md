# Demo evidence

Place assignment screenshots here after running the CRUD walkthrough. Do not add credentials or database connection strings to screenshots.

Recommended captures:

1. `docker compose ps` showing the API and PostgreSQL healthy/running.
2. Create and list responses, including a `quantity` of `0`.
3. `GET /products?keyword=keyboard` filtering the list.
4. PostgreSQL rows showing `created_at` and `updated_at`.
5. The `404` response after deleting a product.
