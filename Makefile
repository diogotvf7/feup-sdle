SERVER_DIR := src/server/main
ROUTER_DIR := src/router
CLIENT_DIR := src/client

SERVER_SCRIPT := launch_servers.sh
ROUTER_SCRIPT := launch_routers.sh
CLIENT_SCRIPT := launch_clients.sh

start: start_servers start_routers start_clients
	@echo "All components started!"

start_servers:
	@echo "Starting servers..."
	cd $(SERVER_DIR) && bash ./$(SERVER_SCRIPT)

start_routers:
	@echo "Starting routers..."
	cd $(ROUTER_DIR) && bash ./$(ROUTER_SCRIPT)

start_clients:
	@echo "Starting clients..."
	cd $(CLIENT_DIR) && bash ./$(CLIENT_SCRIPT)
