.PHONY: setup run test test-race test-integration benchmark demo dashboard evaluate
setup:
	go mod download
	cd apps/dashboard && npm ci && npx playwright install chromium
run:
	go run ./cmd/gateway
dashboard:
	cd apps/dashboard && npm run dev
test:
	go test ./...
	go vet ./...
test-race:
	go test -race ./...
test-integration:
	@set -e; db=$$(docker run -d --rm -e POSTGRES_PASSWORD=local -p 127.0.0.1::5432 postgres:17-alpine); trap 'docker stop $$db >/dev/null' EXIT; \
	for i in $$(seq 1 40); do docker exec $$db pg_isready -h 127.0.0.1 -U postgres >/dev/null && break; sleep 1; done; \
	cat migrations/*.sql | docker exec -i $$db psql -U postgres -v ON_ERROR_STOP=1; \
	port=$$(docker port $$db 5432/tcp | cut -d: -f2); \
	TEST_DATABASE_URL=postgres://postgres:local@127.0.0.1:$$port/postgres go test -count=1 -race ./internal/gateway
benchmark:
	sh benchmarks/run.sh
demo:
	go run ./cmd/cli
evaluate:
	go run ./cmd/evaluate

.PHONY: generate
generate:
	docker run --rm -v "$(CURDIR):/src" -w /src sqlc/sqlc:1.30.0 generate
