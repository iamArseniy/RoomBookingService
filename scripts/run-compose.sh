#!/usr/bin/env bash
set -e

TAG="local"

while getopts "t:" opt; do
  case "$opt" in
    t) TAG="$OPTARG" ;;
    *) echo "Usage: $0 -t <tag>"; exit 1 ;;
  esac
done

export APP_TAG="${TAG}"

echo "Starting docker compose with image tag: ${APP_TAG}"
docker compose up -d --build
