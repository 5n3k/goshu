PROG_NAME := goshu
BUILD_DIR := bin
MAIN_FILE := .

GO := go

.PHONY: all build run test clean

all: build

build: 
	@mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BUILD_DIR)/$(PROG_NAME) $(MAIN_FILE)

run:
	$(GO) run $(MAIN_FILE)

test:
	$(GO) test -v ./...

clean:
	rm -rf $(BUILD_DIR)
