PORTS=(3000 3010 3020 3030 3040)
FILENAME="serverrunner.go"

for PORT in "${PORTS[@]}"; do
  echo "Starting router on port $PORT in a new terminal..."
  gnome-terminal -- bash -c "go run $FILENAME -port=$PORT; exec bash"
done

wait
