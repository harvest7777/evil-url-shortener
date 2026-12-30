KUBECTL := kubectl --context orbstack

.PHONY: up down forward links argocd-password

up: .env
	$(KUBECTL) apply --server-side --force-conflicts -k argocd
	$(KUBECTL) create namespace url-shortener --dry-run=client -o yaml | $(KUBECTL) apply -f -
	$(KUBECTL) create secret generic settings -n url-shortener --from-env-file=.env --dry-run=client -o yaml | $(KUBECTL) apply -f -
	$(KUBECTL) wait crd/applications.argoproj.io --for=condition=Established --timeout=60s
	$(KUBECTL) wait deployment --all -n argocd --for=condition=Available --timeout=300s
	$(KUBECTL) apply -f argocd/application.yaml
	$(KUBECTL) wait application/url-shortener -n argocd --for=jsonpath='{.status.sync.status}'=Synced --timeout=300s
	$(KUBECTL) wait application/url-shortener -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=300s
	@$(MAKE) --no-print-directory forward

forward:
	scripts/start-port-forward.sh
	@$(MAKE) --no-print-directory links

down:
	scripts/stop-port-forward.sh
	$(KUBECTL) delete -f argocd/application.yaml --ignore-not-found
	$(KUBECTL) delete namespace url-shortener --ignore-not-found
	$(KUBECTL) delete -k argocd --ignore-not-found

links:
	@echo
	@echo "App                 http://localhost:8080/hello"
	@echo "App metrics         http://localhost:8080/metrics"
	@echo "Dashboard           http://localhost:3000/d/url-shortener/url-shortener"
	@echo "Prometheus          http://localhost:9090"
	@echo "Prometheus targets  http://localhost:9090/targets"
	@echo "Postgres            localhost:5433"
	@echo "Argo CD             http://localhost:8081"
	@echo "                    user admin, password from: make argocd-password"

argocd-password:
	@$(KUBECTL) get secret argocd-initial-admin-secret -n argocd -o jsonpath='{.data.password}' | base64 -d
	@echo

.env:
	cp .env.example .env
