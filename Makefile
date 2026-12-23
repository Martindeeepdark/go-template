APP     ?= $(notdir $(CURDIR))
CONFIG  := configs/config.yaml
BIN_DIR := bin

IMAGE   := $(APP)
TAG     := $(shell git describe --tags --always --dirty 2>/dev/null || echo "latest")

.PHONY: build run clean docker-build

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP) ./cmd

# Usage: make run SVC=user-service
# Usage: make run SVC=order-service
run: build
	$(BIN_DIR)/$(APP) $(if $(SVC),$(SVC) --config $(CONFIG),demo)

docker-build:
	docker build $(BUILD_ARGS) -f build/Dockerfile -t $(IMAGE):$(TAG) -t $(IMAGE):latest .

clean:
	@rm -rf $(BIN_DIR)
