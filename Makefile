.PHONY: test-api build-api run-api dev-web build-web typecheck-web media check

test-api:
	cd services/api && go test -v ./...

build-api:
	cd services/api && go build -o /tmp/accountings-pro-api ./cmd/api

run-api:
	cd services/api && go run ./cmd/api

dev-web:
	cd apps/web && bun run dev

build-web:
	cd apps/web && bun run build

typecheck-web:
	cd apps/web && bun run typecheck

media:
	cd apps/web && bun run media

check: test-api typecheck-web build-web
