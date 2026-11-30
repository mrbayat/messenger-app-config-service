.PHONY: build build-migrate run configcheck health test integration-test vet fmt proto migrate-up migrate-down migrate-version migrate-force migrate-goto clean

BINARY := bin/app-config-service
MIGRATE_BINARY := bin/migrate

build:
	@mkdir -p bin
	@cd src && go build -o ../$(BINARY) ./cmd/server

build-migrate:
	@mkdir -p bin
	@cd src && go build -o ../$(MIGRATE_BINARY) ./cmd/migrate

run:
	@./src/run.local.sh

configcheck:
	@./src/run.local.sh go run ./cmd/configcheck

health:
	@GRPC_PORT=$${GRPC_PORT:-9096} ./$(BINARY) health

test:
	@cd src && go test -race -count=1 ./...

integration-test:
	@cd tests/integration && npm test

vet:
	@cd src && go vet ./...

fmt:
	@cd src && gofmt -s -w ./cmd ./internal

proto:
	@mkdir -p src/gen/proto
	@protoc \
		-I src/proto \
		--go_out=src/gen/proto --go_opt=paths=source_relative \
		--go-grpc_out=src/gen/proto --go-grpc_opt=paths=source_relative \
		src/proto/clientconfig/v1/client_config.proto

migrate-up:
	@./src/run.local.sh go run ./cmd/migrate -cmd up -path file://migrations

migrate-down:
	@./src/run.local.sh go run ./cmd/migrate -cmd down -path file://migrations $(if $(STEPS),-arg $(STEPS),)

migrate-version:
	@./src/run.local.sh go run ./cmd/migrate -cmd version -path file://migrations

migrate-force:
	@./src/run.local.sh go run ./cmd/migrate -cmd force -path file://migrations -arg $(VERSION)

migrate-goto:
	@./src/run.local.sh go run ./cmd/migrate -cmd goto -path file://migrations -arg $(VERSION)

clean:
	@rm -rf bin
