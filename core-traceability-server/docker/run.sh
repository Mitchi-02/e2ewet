#!/bin/bash

set -e

# Configuration
IMAGE_NAME="core-traceability-server"
CONTAINER_NAME="core-traceability-server-container"

# Cleanup function to remove image
cleanup() {
    echo -e "\n\nCleaning up Docker image..."
    docker rmi "${IMAGE_NAME}:latest" 2>/dev/null || true
}

trap cleanup EXIT

echo "Building Docker image..."
cd "$(dirname "$0")/.."
docker build -f docker/Dockerfile -t "${IMAGE_NAME}:latest" .

echo -e "\nStarting container...\n\n"

ENV_VARS=""
if [ -f ".env" ]; then
    echo -e "Loading environment variables from .env file\n\n"
    ENV_VARS="--env-file .env"
fi

docker run --rm \
    --name "${CONTAINER_NAME}" \
    --network host \
    ${ENV_VARS} \
    "${IMAGE_NAME}:latest"
