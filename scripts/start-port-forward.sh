#!/bin/bash

scripts/stop-port-forward.sh

run_in_own_process_group() { set -m; }
run_in_own_process_group

nohup scripts/port-forward.sh > .port-forward.log 2>&1 < /dev/null &
echo $! > .port-forward.pid

for port in 8080 3000 9090 5433 8081; do
  for _ in {1..20}; do
    nc -z 127.0.0.1 "$port" 2> /dev/null && continue 2
    sleep 0.5
  done
  echo "Nothing is answering on localhost:$port, see .port-forward.log" >&2
  exit 1
done
