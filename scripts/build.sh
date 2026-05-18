#!/usr/bin/env bash
set -e

TAG="local"

while getopts "t:" opt; do
  case "$opt" in
    t) TAG="$OPTARG" ;;
    *) echo "Usage: $0 -t <tag>"; exit 1 ;;
  esac
done

echo "Building image room-booking:${TAG}"
docker build -t room-booking:${TAG} .

