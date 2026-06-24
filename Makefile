.PHONY: contracts contracts-check verify-contract verify-generality swagger up down dev-db

OPENAPI_SRC := contracts/openapi.yaml
OPENAPI_DST := backend/internal/contract/openapi.yaml
TS_OUT := frontend/src/api/schema.d.ts
GO_TYPES := backend/internal/contract/types.gen.go

contracts: ## copy openapi.yaml + regen TS + Go types
	@mkdir -p backend/internal/contract frontend/src/api
	cp $(OPENAPI_SRC) $(OPENAPI_DST)
	cd frontend && pnpm exec openapi-typescript ../$(OPENAPI_SRC) -o src/api/schema.d.ts
	cd backend && go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 \
		-generate types -package contract -o internal/contract/types.gen.go ../$(OPENAPI_SRC)

contracts-check: contracts ## regen + fail if git dirty
	@git diff --exit-code $(OPENAPI_DST) $(TS_OUT) $(GO_TYPES) || \
		(echo "contract artifacts out of date — run make contracts" && exit 1)

verify-contract: ## integration test against running API
	cd backend && go test ./internal/http/... -run TestContract -count=1 -v

verify-generality: ## demo-layer isolation + compose minimal profile smoke
	@docker compose --profile minimal config -q >/dev/null && echo "minimal profile: OK"
	cd backend && go test ./internal/http/... -run TestGenerality -count=1 -v

swagger: ## print local Swagger UI URL
	@echo "http://localhost:8080/swagger/"

up: ## docker compose up (full profile)
	docker compose --profile full up -d --build

down: ## docker compose down
	docker compose --profile full down

dev-db: ## infra + host ports for host-native dev
	docker compose -f docker-compose.yml -f docker-compose.ports.yml --profile full up -d postgres redis mongo
