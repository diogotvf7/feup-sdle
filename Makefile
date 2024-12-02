CLIENT_CMD = go run src/client/client.go
SERVER_CMD = go run src/server/main.go
ROUTER_CMD = go run src/router/main/main.go

PORTS = 5500

all: start_clients

start_clients: $(PORTS)

start_servers:
	@echo "Starting server..."
	$(SERVER_CMD) 

5500:	
	@echo "Starting client on port 5500..."
	$(CLIENT_CMD) --port 5500

start_routers:
	@echo "Starting routers"
	$(ROUTER_CMD)