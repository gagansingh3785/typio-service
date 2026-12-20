PROJECT_PATH := $(abspath .)
OUT_FOLDER := $(PROJECT_PATH)/out

TOOLS_DIR := $(abspath ./.tools)
TOOLS_MOD_DIR := $(abspath ./tools)

.PHONY: fumpt imports lint mockery-init generate-mocks drop-db create-db reset-db clean build test start-server

############################################### TOOLS ###############################################

$(TOOLS_DIR)/gofumpt: $(TOOLS_MOD_DIR)/go.mod $(TOOLS_MOD_DIR)/go.sum
	cd $(TOOLS_MOD_DIR) && go build -o $(TOOLS_DIR)/gofumpt mvdan.cc/gofumpt

$(TOOLS_DIR)/gci: $(TOOLS_MOD_DIR)/go.mod $(TOOLS_MOD_DIR)/go.sum
	cd $(TOOLS_MOD_DIR) && go build -o $(TOOLS_DIR)/gci github.com/daixiang0/gci

$(TOOLS_DIR)/golang-lint: $(TOOLS_MOD_DIR)/go.mod $(TOOLS_MOD_DIR)/go.sum
	cd $(TOOLS_MOD_DIR) && go build -o $(TOOLS_DIR)/golang-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint

$(TOOLS_DIR)/mockery: $(TOOLS_MOD_DIR)/go.mod $(TOOLS_MOD_DIR)/go.sum
	cd $(TOOLS_MOD_DIR) && go build -o $(TOOLS_DIR)/mockery github.com/vektra/mockery/v3

############################################### FORMAT ###############################################

fumpt: $(TOOLS_DIR)/gofumpt
	$(TOOLS_DIR)/gofumpt -w .

imports: $(TOOLS_DIR)/gci
	$(TOOLS_DIR)/gci write -s standard -s default -s "prefix(github.com)" .

lint: $(TOOLS_DIR)/golang-lint
	$(TOOLS_DIR)/golang-lint run --config $(PROJECT_PATH)/.golangci.yaml

############################################### GENERATE ###############################################

mockery-init: $(TOOLS_DIR)/mockery
	$(TOOLS_DIR)/mockery init github.com/gagansingh3785/typio-service/...


generate-mocks: $(TOOLS_DIR)/mockery
	$(TOOLS_DIR)/mockery --config $(PROJECT_PATH)/.mockery.yml

############################################### DATABASE ###############################################

DB_HOST := localhost
DB_PORT := 5432
DB_USER := postgres
DB_NAME := typio
# DB_PASSWORD := postgres

drop-db:
	psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -c "DROP DATABASE $(DB_NAME)"

create-db:
	psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -c "CREATE DATABASE $(DB_NAME)"

reset-db: drop-db create-db

migrate-up: build
	$(OUT_FOLDER)/typio-service migrations:run


############################################### BUILD ###############################################
clean:
	rm -rf "$(OUT_FOLDER)"

build: clean
	mkdir -p "$(OUT_FOLDER)"
	go build -o $(OUT_FOLDER)/typio-service

test:
	go test ./...

start-server: build
	$(OUT_FOLDER)/typio-service start-server

