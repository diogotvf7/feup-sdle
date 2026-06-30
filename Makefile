SERVER_DIR := src/server/main
ROUTER_DIR := src/router
CLIENT_DIR := src/client
CLEAN_DIR_LOCALS := src/database/locals
CLEAN_DIR_SERVERS := src/database/server


GOSSIP_SCRIPT := tmux.sh
SERVER_SCRIPT := launch_servers_arch.sh
ROUTER_SCRIPT := launch_routers_arch.sh
CLIENT_SCRIPT := launch_clients_arch.sh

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

clean_db: clean_db_locals clean_db_servers

clean_db_servers:
	@echo "Cleaning .db files in $(CLEAN_DIR_SERVERS)..."
	rm -f $(CLEAN_DIR_SERVERS)/*.db

clean_db_locals:
	@echo "Cleaning .db files in $(CLEAN_DIR_LOCALS)..."
	rm -f $(CLEAN_DIR_LOCALS)/*.db

gossip: 
	@echo "Starting gossip protocol..."
	cd $(SERVER_DIR) && bash ./$(GOSSIP_SCRIPT)
