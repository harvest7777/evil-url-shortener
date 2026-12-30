#!/bin/bash

keep_forwarding() {
  while true; do
    kubectl --context orbstack port-forward -n "$1" "svc/$2" "$3"
    sleep 1
  done
}

keep_forwarding url-shortener app 8080:8080 &
keep_forwarding url-shortener grafana 3000:3000 &
keep_forwarding url-shortener prometheus 9090:9090 &
keep_forwarding url-shortener db 5433:5432 &
keep_forwarding argocd argocd-server 8081:80 &
wait
