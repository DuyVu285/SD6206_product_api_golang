.PHONY: test run down logs

test:
	docker run --rm -v "$(CURDIR):/src" -w /src golang:1.24-alpine go test ./...

run:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f api
