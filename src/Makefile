.PHONY: server client clean

# Directories
SERVER_DIR := server
CLIENT_DIR := client

# Go server executable
SERVER_BINARY := $(SERVER_DIR)/main

# Default target
all: server client

server: $(SERVER_BINARY)
	@echo "Running server..."
	@./$(SERVER_BINARY)

client:
	@echo "Running client..."
	@python3 $(CLIENT_DIR)/client.py

$(SERVER_BINARY): $(SERVER_DIR)/main.go
	@echo "Checking and compiling Go server if necessary..."
	@cd $(SERVER_DIR) && go mod init example.com/server || true
	@cd $(SERVER_DIR) && go get github.com/pebbe/zmq4
	@go build -o $(SERVER_BINARY) $(SERVER_DIR)/main.go

clean:
	@echo "Cleaning up..."
	@rm -f $(SERVER_BINARY)
