#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
ROOT_DIR=$(cd -- "${SCRIPT_DIR}/.." && pwd)

IMAGE_NAME="${IMAGE_NAME:-asp_api}"
IMAGE_TAG="${IMAGE_TAG:-latest}"

if [ "${1:-}" != "" ]; then
  IMAGE_NAME="$1"
fi

if [ "${2:-}" != "" ]; then
  IMAGE_TAG="$2"
fi

DOCKERFILE="${DOCKERFILE:-${SCRIPT_DIR}/Dockerfile}"

if [ "${PLATFORM:-}" = "" ] && [ "$(uname -s)" = "Darwin" ]; then
  PLATFORM="linux/amd64"
  export PLATFORM
  echo "Defaulting PLATFORM to ${PLATFORM} (macOS host, targeting amd64 server)"
fi

BUILD_ARGS=()
if [ "${PLATFORM:-}" != "" ]; then
  BUILD_ARGS+=(--platform "${PLATFORM}")
fi
if [ "${NO_CACHE:-}" = "1" ]; then
  BUILD_ARGS+=(--no-cache)
fi

echo "Building image ${IMAGE_NAME}:${IMAGE_TAG}"

if [ "${#BUILD_ARGS[@]}" -gt 0 ]; then
  docker build "${BUILD_ARGS[@]}" -f "${DOCKERFILE}" -t "${IMAGE_NAME}:${IMAGE_TAG}" "${ROOT_DIR}"
else
  docker build -f "${DOCKERFILE}" -t "${IMAGE_NAME}:${IMAGE_TAG}" "${ROOT_DIR}"
fi
