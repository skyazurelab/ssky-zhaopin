PYTHON ?= python
GO ?= go
SERVER := server

.PHONY: check fmt vet test test-mysql contract sdk build up down migrate seed

check: fmt vet test contract sdk

fmt:
	@cd $(SERVER) && test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

vet:
	cd $(SERVER) && $(GO) build ./... && $(GO) vet ./...

test:
	cd $(SERVER) && $(GO) test ./... -count=1 -timeout 1800s

test-mysql:
	cd $(SERVER) && RECRUIT_TEST_DRIVER=mysql $(GO) test ./... -count=1 -timeout 3600s

contract:
	$(PYTHON) tools/openapi/validate.py
	$(PYTHON) tools/openapi/check_examples.py
	$(PYTHON) tools/openapi/check_capabilities.py
	$(PYTHON) tools/db/check_ddl.py
	$(PYTHON) tools/db/gen_schema_from_ddl.py --check
	$(PYTHON) tools/domain/check_permissions.py
	$(PYTHON) tools/exec/check_routes.py

sdk:
	cd sdk/go && $(GO) build ./... && $(GO) vet ./...
	node sdk/ts/node_modules/typescript/bin/tsc -p sdk/ts/tsconfig.examples.json

build:
	cd $(SERVER) && $(GO) build -o ../bin/server ./cmd

up:
	docker compose up -d --build

down:
	docker compose down

migrate:
	cd $(SERVER) && $(GO) run ./hack/migrate

seed:
	cd $(SERVER) && $(GO) run ./hack/migrate --seed