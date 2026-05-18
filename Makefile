TAG ?= local
NAMESPACE ?= arseniy17052026
APP_PORT ?= 8080
GRAFANA_PORT ?= 3000
LOKI_PORT ?= 3101

.PHONY: help build compose-up compose-down compose-clean compose-logs \
        k8s-deploy k8s-status k8s-app-forward k8s-grafana-forward k8s-loki-forward \
        k8s-app-logs k8s-promtail-logs k8s-loki-labels k8s-generate-log

help:
	@echo "Available commands:"
	@echo "  make build TAG=local              - build Docker image"
	@echo "  make compose-up TAG=local         - run app with Docker Compose"
	@echo "  make compose-down                 - stop Docker Compose"
	@echo "  make compose-clean                - stop Compose and remove volumes"
	@echo "  make compose-logs                 - show Compose logs"
	@echo ""
	@echo "  make k8s-deploy TAG=local         - deploy to Minikube"
	@echo "  make k8s-status                   - show namespace, pods and services"
	@echo "  make k8s-app-forward              - port-forward app to localhost:8080"
	@echo "  make k8s-grafana-forward          - port-forward Grafana to localhost:3000"
	@echo "  make k8s-loki-forward             - port-forward Loki to localhost:3101"
	@echo "  make k8s-generate-log             - call /_info and generate app log"
	@echo "  make k8s-loki-labels              - check Loki labels"
	@echo "  make k8s-app-logs                 - show app logs"
	@echo "  make k8s-promtail-logs            - show Promtail logs"

build:
	chmod +x scripts/*.sh
	./scripts/build.sh -t $(TAG)

compose-up:
	chmod +x scripts/*.sh
	./scripts/run-compose.sh -t $(TAG)

compose-down:
	docker compose down

compose-clean:
	docker compose down -v --remove-orphans

compose-logs:
	docker compose logs -f app promtail loki grafana

k8s-deploy:
	chmod +x scripts/*.sh
	./scripts/deploy-minikube.sh -t $(TAG)

k8s-status:
	kubectl get ns | grep $(NAMESPACE) || true
	kubectl get pods -n $(NAMESPACE) -o wide
	kubectl get svc -n $(NAMESPACE)

k8s-app-forward:
	kubectl port-forward -n $(NAMESPACE) svc/room-booking $(APP_PORT):80

k8s-grafana-forward:
	kubectl port-forward -n $(NAMESPACE) svc/grafana $(GRAFANA_PORT):3000

k8s-loki-forward:
	kubectl port-forward -n $(NAMESPACE) svc/loki $(LOKI_PORT):3100

k8s-generate-log:
	curl http://localhost:$(APP_PORT)/_info

k8s-loki-labels:
	curl http://localhost:$(LOKI_PORT)/loki/api/v1/labels

k8s-app-logs:
	kubectl logs -n $(NAMESPACE) deploy/room-booking --tail=100

k8s-promtail-logs:
	kubectl logs -n $(NAMESPACE) daemonset/promtail --tail=100