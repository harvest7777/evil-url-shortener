#!/bin/bash

pid_file=.port-forward.pid
[ -f "$pid_file" ] || exit 0

pid=$(cat "$pid_file")
rm "$pid_file"

if ps -o command= -p "$pid" | grep -q scripts/port-forward.sh; then
  kill -- "-$pid"
fi
