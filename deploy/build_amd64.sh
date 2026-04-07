#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
ROOT_DIR=$(cd -- "${SCRIPT_DIR}/.." && pwd)

OUTPUT_DIR="${OUTPUT_DIR:-${ROOT_DIR}/bin}"
OUTPUT_NAME="${OUTPUT_NAME:-asp_api_linux_amd64}"

mkdir -p "${OUTPUT_DIR}"

echo "Building linux/amd64 binary -> ${OUTPUT_DIR}/${OUTPUT_NAME}"

GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go build -o "${OUTPUT_DIR}/${OUTPUT_NAME}" "${ROOT_DIR}/cmd/api/main.go"
