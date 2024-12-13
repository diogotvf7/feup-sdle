PORTS=(3000 3010 3020 3030 3040)
FILENAME="serverrunner.go"

for PORT in "${PORTS[@]}"; do
  echo "Starting server on port $PORT in a new xterm window..."
  xterm -hold -e "go run $FILENAME -port=$PORT" &
done

wait
