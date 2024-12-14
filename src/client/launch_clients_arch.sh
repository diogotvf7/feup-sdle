PORTS=(5500 6000)
FILENAME="client.go"

for PORT in "${PORTS[@]}"; do
  echo "Starting client on port $PORT in a new terminal..."
  xfce4-terminal -x bash -c "go run $FILENAME -port=$PORT; exec bash"
done

wait

