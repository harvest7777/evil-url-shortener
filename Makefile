KUBECTL := kubectl --context orbstack
APP_HOST := url-shortener.svc.cluster.local

.PHONY: up down links argocd-password

up: .env
	$(KUBECTL) apply --server-side --force-conflicts -k argocd
	$(KUBECTL) create namespace url-shortener --dry-run=client -o yaml | $(KUBECTL) apply -f -
	$(KUBECTL) create secret generic settings -n url-shortener --from-env-file=.env --dry-run=client -o yaml | $(KUBECTL) apply -f -
	$(KUBECTL) wait crd/applications.argoproj.io --for=condition=Established --timeout=60s
	$(KUBECTL) wait deployment --all -n argocd --for=condition=Available --timeout=300s
	$(KUBECTL) apply -f argocd/application.yaml
	$(KUBECTL) wait application/url-shortener -n argocd --for=jsonpath='{.status.sync.status}'=Synced --timeout=300s
	$(KUBECTL) wait application/url-shortener -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=300s
	@$(MAKE) --no-print-directory links

down:
	$(KUBECTL) delete -f argocd/application.yaml --ignore-not-found
	$(KUBECTL) delete namespace url-shortener --ignore-not-found
	$(KUBECTL) delete -k argocd --ignore-not-found

links:
	@echo
	@echo "App                 http://app.$(APP_HOST):8080/hello"
	@echo "App metrics         http://app.$(APP_HOST):8080/metrics"
	@echo "Dashboard           http://grafana.$(APP_HOST):3000/d/url-shortener/url-shortener"
	@echo "Prometheus          http://prometheus.$(APP_HOST):9090"
	@echo "Prometheus targets  http://prometheus.$(APP_HOST):9090/targets"
	@echo "Postgres            db.$(APP_HOST):5432"
	@echo "Argo CD             http://argocd-server.argocd.svc.cluster.local"
	@echo "                    user admin, password from: make argocd-password"

argocd-password:
	@$(KUBECTL) get secret argocd-initial-admin-secret -n argocd -o jsonpath='{.data.password}' | base64 -d
	@echo

.env:
	cp .env.example .env
