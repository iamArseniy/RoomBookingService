#!/usr/bin/env bash
set -euo pipefail

TAG="local"
NAMESPACE="arseniy17052026"
IMAGE_NAME="room-booking"

while getopts "t:" opt; do
  case "$opt" in
    t) TAG="$OPTARG" ;;
    *)
      echo "Usage: $0 -t <tag>"
      exit 1
      ;;
  esac
done

FULL_IMAGE="${IMAGE_NAME}:${TAG}"
APP_MANIFEST="/tmp/room-booking-app-${TAG}.yaml"

echo "Checking required tools..."

command -v docker >/dev/null 2>&1 || { echo "docker is not installed"; exit 1; }
command -v kubectl >/dev/null 2>&1 || { echo "kubectl is not installed"; exit 1; }
command -v minikube >/dev/null 2>&1 || { echo "minikube is not installed"; exit 1; }

echo "Starting Minikube if needed..."
if ! minikube status >/dev/null 2>&1; then
  minikube start --driver=docker
fi

echo "Building Docker image: ${FULL_IMAGE}"
docker build -t "${FULL_IMAGE}" .

echo "Loading image into Minikube: ${FULL_IMAGE}"
minikube image load "${FULL_IMAGE}"

echo "Applying namespace..."
kubectl apply -f k8s/00-namespace.yaml

echo "Applying PostgreSQL..."
kubectl apply -f k8s/01-postgres.yaml

echo "Waiting for PostgreSQL deployment..."
kubectl rollout status deployment/postgres -n "${NAMESPACE}" --timeout=120s

echo "Applying migrations ConfigMap..."
kubectl apply -f k8s/01-migrations-configmap.yaml

echo "Recreating migration Job..."
kubectl delete job db-migrate -n "${NAMESPACE}" --ignore-not-found=true
kubectl apply -f k8s/02-migrate.yaml

echo "Waiting for migration Job..."
kubectl wait --for=condition=complete job/db-migrate -n "${NAMESPACE}" --timeout=120s

echo "Preparing application manifest with tag: ${TAG}"
sed "s|room-booking:TAG_PLACEHOLDER|${FULL_IMAGE}|g" k8s/02-app.yaml > "${APP_MANIFEST}"

echo "Applying application..."
kubectl apply -f "${APP_MANIFEST}"

echo "Applying Loki..."
kubectl apply -f k8s/03-loki.yaml

echo "Applying Grafana..."
kubectl apply -f k8s/04-grafana.yaml

echo "Applying Promtail RBAC..."
kubectl apply -f k8s/05-promtail-rbac.yaml

echo "Applying Promtail..."
kubectl apply -f k8s/06-promtail.yaml

echo "Waiting for application..."
kubectl rollout status deployment/room-booking -n "${NAMESPACE}" --timeout=120s

echo "Waiting for Grafana..."
kubectl rollout status deployment/grafana -n "${NAMESPACE}" --timeout=120s

echo "Waiting for Loki..."
kubectl rollout status deployment/loki -n "${NAMESPACE}" --timeout=120s

echo
echo "Done."
echo
echo "Namespace:"
echo "  ${NAMESPACE}"
echo
echo "Application:"
echo "  http://$(minikube ip):30080"
echo
echo "Grafana:"
echo "  http://$(minikube ip):30300"
echo
echo "Useful commands:"
echo "  kubectl get pods -n ${NAMESPACE} -o wide"
echo "  kubectl get svc -n ${NAMESPACE}"
echo "  kubectl logs -n ${NAMESPACE} -l app=room-booking"
echo
echo "Grafana Loki query:"
echo "  {namespace=\"${NAMESPACE}\", app=\"room-booking\"}"