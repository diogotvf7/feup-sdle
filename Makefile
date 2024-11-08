REDIS_CMD = redis-server
CLIENT_CMD = python3 client.py

PORTS = 5500

all: start_redis start_clients

start_redis:
	@echo "Starting Redis server..."
	@redis-server --daemonize yes  
	@$(MAKE) -s check_redis  

stop_redis:
	@echo "Stopping Redis server..."
	@redis-cli shutdown

check_redis:
	@echo "Checking Redis server status..."
	@redis-cli ping | grep -q PONG && echo "Redis is running and ready!" || (echo "Redis failed to start." && exit 1)


start_clients: $(PORTS)

5500:
	@echo "Starting client on port 5500..."
	$(CLIENT_CMD) --port 5500


clean:
	@echo "Clearing Redis database..."
	@redis-cli flushall 
	@echo "Stopping redis..."
	@make stop_redis

