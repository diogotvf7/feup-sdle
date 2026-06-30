#!/bin/bash

SESSION_NAME="gossip-test"

if tmux has-session -t $SESSION_NAME 2>/dev/null; then
    tmux kill-session -t $SESSION_NAME
fi
tmux new-session -d -s $SESSION_NAME

tmux split-window -h
tmux split-window -v
tmux split-window -v
tmux select-pane -t 0
tmux split-window -v
tmux split-window -v

tmux send-keys -t 0 "go run serverrunner.go -port=3000" C-m
tmux send-keys -t 1 "go run serverrunner.go -port=3010" C-m
tmux send-keys -t 2 "go run serverrunner.go -port=3020" C-m
tmux send-keys -t 3 "go run serverrunner.go -port=3030" C-m
tmux send-keys -t 4 "go run serverrunner.go -port=3040" C-m

tmux select-pane -t 0

tmux attach-session -t $SESSION_NAME