#!/usr/bin/env bash
set -euo pipefail

IMAGE_NAME="${1:-hwj-go-0226-benzhi:local}"
PLATFORM="${2:-linux/amd64}"
BUILDER="${BUILDER:-default}"

case "${PLATFORM}" in
  linux/amd64|linux/arm64) ;;
  *)
    printf '不支持的平台：%s\n' "${PLATFORM}" >&2
    exit 2
    ;;
esac

docker buildx build \
  --builder "${BUILDER}" \
  --platform "${PLATFORM}" \
  --network none \
  --load \
  -f benzhi.Dockerfile \
  --tag "${IMAGE_NAME}" \
  .
