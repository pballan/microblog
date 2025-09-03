BINARY_NAME=microblog
BIN_DIR=./bin
MAIN_PACKAGE=./bin/microblog

.PHONY: all build run test clean tidy

all: build

build:
	go build -o $(BIN_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)

run: tidy
	go run $(MAIN_PACKAGE)

test:
	go test -v ./...

clean:
	@if [ -f $(BIN_DIR)/$(BINARY_NAME) ]; then rm $(BIN_DIR)/$(BINARY_NAME); fi; rm -rf __debug_bin*

tidy:
	@$(go mod tidy)
