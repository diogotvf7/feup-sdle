PORTS=(5500 6000)
FILENAME="client.go"

for PORT in "${PORTS[@]}"; do
  echo "Starting client on port $PORT in a new terminal..."
  gnome-terminal -- bash -c "go run $FILENAME -port=$PORT; exec bash"
done

wait

