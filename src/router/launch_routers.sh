PORTS=(4000 4010)
FILENAME="main/router.go"

for PORT in "${PORTS[@]}"; do
  echo "Starting router on port $PORT in a new terminal..."
  xfce4-terminal -x bash -c "go run $FILENAME -port=$PORT; exec bash"
done

wait
