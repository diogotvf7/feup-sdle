PORTS=(5500 6000)
FILENAME="client.go"

for PORT in "${PORTS[@]}"; do
  echo "Starting client on port $PORT in a new xterm window..."
  xterm -hold -e "go run $FILENAME -port=$PORT" &
done

wait

