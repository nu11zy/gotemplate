BIN_DIR=$(PWD)/bin
APP_DIR=$(PWD)/cmd/gotemplate
VERSION=$(shell if [ "$(ARTIFACT_VERSION)" = "" ]; then echo 0.0.0; else echo $(ARTIFACT_VERSION); fi)
LD_FLAGS=-s -w -X gotemplate/internal/config.AppVersion=$(VERSION)
BUILD_FLAGS=-trimpath #-mod=vendor

build: ## Build binary
	@mkdir -p ${BIN_DIR}
	@CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags="$(LD_FLAGS)" -o ${BIN_DIR} ${APP_DIR}

build-release: ## Build release binary
	@mkdir -p ${BIN_DIR}
	@CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags="$(LD_FLAGS)" -o ${BIN_DIR}/${ARTIFACT_NAME} ${APP_DIR}
	@strip bin/${ARTIFACT_NAME}

test: ## Run tests
	@go test ./...

db: ## Generate database code from SQL schema using sqlc
	@go tool sqlc generate -f sqldb/sqlc.yaml

proto: ## Generate Protobuf files using buf
	@go tool buf generate --template api/buf.gen.yaml

openapi: ## Generate API code from OpenAPI schema using ogen
	@go tool ogen --config api/ogen.yaml --target internal/generated/openapi --package oapi --clean api/openapi/openapi.yaml

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
