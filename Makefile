SHELL := /bin/bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := check

TLA_JAR ?= $(HOME)/tools/tla2tools.jar
TLA_COMMUNITY_JAR ?= $(HOME)/tools/CommunityModules-deps.jar
TRIPMATE_TEST_DATABASE_URL ?= postgres://tripmate:tripmate@localhost:5432/tripmate_test?sslmode=disable
export TRIPMATE_TEST_DATABASE_URL

.PHONY: migrations security hooks gen-go gen-web check gen drift lint arch test coverage tla web-install web-check db-up db-down build

check: drift lint migrations test coverage tla web-check

hooks:
	git config core.hooksPath .githooks

gen: gen-go gen-web

gen-go:
	cd backend && go run ./cmd/statechartgen \
		--spec ../specs/statecharts/trip-lifecycle.json \
		--go-out internal/domain/trip/lifecycle_gen.go --go-package trip \
		--ts-out ../web/src/domain/trip/lifecycle.gen.ts \
		--md-out ../docs/statecharts/trip-lifecycle.md
	cd backend && go run ./cmd/flaggen --spec ../specs/flags/flags.json --today "$$(date -u +%F)" \
		--go-app-out internal/app/flags_gen.go \
		--go-adapter-out internal/adapters/flags/flags_gen.go \
		--ts-out ../web/src/application/flags.gen.ts
	cd backend/internal/adapters/httpapi && go tool oapi-codegen -config oapi-codegen.yaml ../../../../api/openapi.yaml
	cd backend && sqlc generate

gen-web:
	cd web && pnpm run gen:api

drift:
	@snapshot() { git ls-files -m -o --exclude-standard | sort | xargs -r sha256sum; }; \
	before="$$(snapshot)"; $(MAKE) --no-print-directory gen; after="$$(snapshot)"; \
	[ "$$before" = "$$after" ] || { echo "Generated code is stale: run 'make gen' and commit the result"; diff <(echo "$$before") <(echo "$$after"); exit 1; }

lint:
	cd backend && golangci-lint run ./... && golangci-lint fmt --diff ./...

migrations:
	scripts/lint-migrations.sh

security:
	cd backend && go tool govulncheck ./...
	cd web && pnpm audit --prod --audit-level high

arch:
	cd backend && go test ./archtest/...
	cd web && pnpm run arch

test:
	cd backend && go test -race ./...

coverage:
	cd backend && go test -coverpkg=./internal/... -coverprofile=coverage.out ./... >/dev/null && go run ./cmd/covergate coverage.json coverage.out

tla:
	cd specs/tla && java -XX:+UseParallelGC -cp $(TLA_JAR):$(TLA_COMMUNITY_JAR) tlc2.TLC -workers auto -deadlock -config TripLifecycle.cfg TripLifecycle.tla

web-install:
	cd web && pnpm install --frozen-lockfile

web-check:
	cd web && pnpm run check

build:
	cd backend && CGO_ENABLED=0 go build -o bin/api ./cmd/api
	cd web && pnpm run build

db-up:
	docker run -d --name tripmate-pg -e POSTGRES_USER=tripmate -e POSTGRES_PASSWORD=tripmate -e POSTGRES_DB=tripmate -p 127.0.0.1:5432:5432 postgres:17-alpine
	until docker exec tripmate-pg pg_isready -h 127.0.0.1 -U tripmate -d tripmate >/dev/null 2>&1; do sleep 1; done
	docker exec tripmate-pg createdb -h 127.0.0.1 -U tripmate tripmate_test

db-down:
	docker rm -f tripmate-pg
