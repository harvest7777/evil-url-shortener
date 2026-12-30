-include .env

.PHONY: up links

up: .env
	docker compose up -d --build
	@$(MAKE) --no-print-directory links

links:
	@echo
	@echo "Dashboard           http://localhost:$(GRAFANA_PORT)/d/url-shortener/url-shortener"
	@echo "Prometheus          http://localhost:$(PROMETHEUS_PORT)"
	@echo "Prometheus targets  http://localhost:$(PROMETHEUS_PORT)/targets"
	@echo "App                 http://localhost:$(PORT)/hello"
	@echo "App metrics         http://localhost:$(PORT)/metrics"
	@echo "Postgres            localhost:$(POSTGRES_PORT)"

.env:
	cp .env.example .env
