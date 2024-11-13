CLIENT_CMD = go run src/client/client.go

PORTS = 5500

all: start_clients

start_clients: $(PORTS)

5500:
	@echo "Starting client on port 5500..."
	$(CLIENT_CMD) --port 5500
