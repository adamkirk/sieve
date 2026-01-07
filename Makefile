DC_PROJECT=pc_sieve
DC=docker compose -f ./docker-compose.yml -p $(DC_PROJECT)
NOW=$(shell date '+%Y-%m-%d %H:%M:%S')
TESTS?=./...
.PHONY: build fmt vet lint-last-commit dc-up dc-down test gen-mocks trivy-scan dc-build dc-exec dc-logs dc-restart

gen-mocks:
	@mockery

build: fmt
	@OUTDIR=/usr/local/bin/sieve VERSION="dev" COMMIT="wip-commit" DATE="$(NOW)" ./scripts/build.sh

fmt:
	@./scripts/fmt.sh

test:
	@./scripts/test.sh $(TESTS)

vet:
	@./scripts/vet.sh

lint-last-commit:
	@npx commitlint --last

trivy-scan:
	@trivy fs .

dc-up:
	$(DC) up -d

dc-build:
	$(DC) build

dc-down:
	$(DC) down --remove-orphans

dc-exec:
	$(DC) exec app bash

dc-logs:
	$(DC) logs -f

dc-restart: dc-down dc-up

