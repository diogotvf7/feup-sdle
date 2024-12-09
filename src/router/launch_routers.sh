PORTS=(4000 4010)
FILENAME="main/router.go"

for PORT in "${PORTS[@]}"; do
  echo "Starting router on port $PORT in a new terminal..."
  xterm -hold -e "go run $FILENAME -port=$PORT" &
done

wait
