#!/usr/bin/env bash

# Bootstrap script for Arch Linux servers.
# Installs Go toolchain and helpers, prepares the project workspace,
# and creates an .env template without touching PostgreSQL (assumed external).

set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${PROJECT_DIR}/.env"
UPLOAD_DIR="${PROJECT_DIR}/uploads"
PACMAN_PKGS=(go git make gcc binutils)

SKIP_PACKAGES=0
SKIP_BUILD=0

usage() {
  cat <<'EOF'
Usage: ./scripts/setup_arch.sh [options]

Options:
  --skip-packages   Skip pacman updates/installs.
  --skip-build      Skip building the binary after downloading modules.
  -h, --help        Show this message.
EOF
}

log() {
  echo "==> $*"
}

ensure_arch() {
  if ! command -v pacman >/dev/null 2>&1; then
    echo "This script is intended for Arch Linux (pacman not found)." >&2
    exit 1
  fi
}

install_packages() {
  [[ "${SKIP_PACKAGES}" -eq 1 ]] && return
  log "Updating package database and installing dependencies: ${PACMAN_PKGS[*]}"
  sudo pacman -Syu --needed --noconfirm "${PACMAN_PKGS[@]}"
  if ! command -v migrate >/dev/null 2>&1; then
    if pacman -Si golang-migrate >/dev/null 2>&1; then
      log "Installing golang-migrate CLI"
      sudo pacman -S --needed --noconfirm golang-migrate
    else
      cat <<'EOWARN'
WARNING: golang-migrate package not found in official repos.
Install it manually (AUR) or place the binary in $PATH so make migrate-* works.
EOWARN
    fi
  fi
}

prepare_env_file() {
  if [[ -f "${ENV_FILE}" ]]; then
    log ".env already exists, skipping template creation"
    return
  fi

  cat <<'EOF' > "${ENV_FILE}"
# Application
APP_PORT=8080
GIN_MODE=release

# Remote PostgreSQL (edit with your external server data)
DB_HOST=remote-db-host
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=crzx-eccomerce
DB_SSLMODE=disable

# Token settings
JWT_SECRET=change-me
JWT_EXPIRES_IN=24h
REFRESH_TOKEN_EXPIRES_IN=720h

# Upload provider (local by default)
UPLOAD_PROVIDER=local
UPLOAD_PATH=./uploads
MAX_UPLOAD_SIZE=10485760

# Optional S3-compatible storage
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
AWS_S3_BUCKET=
AWS_S3_ENDPOINT=
EOF
  log "Created ${ENV_FILE}. Review it and replace placeholders with your remote DB credentials."
}

prepare_upload_dir() {
  mkdir -p "${UPLOAD_DIR}"
  log "Upload directory ready at ${UPLOAD_DIR}"
}

bootstrap_go_modules() {
  log "Downloading Go modules"
  (cd "${PROJECT_DIR}" && go mod download)
}

build_binary() {
  [[ "${SKIP_BUILD}" -eq 1 ]] && return
  log "Building production binary"
  (cd "${PROJECT_DIR}" && make build)
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --skip-packages)
        SKIP_PACKAGES=1
        shift
        ;;
      --skip-build)
        SKIP_BUILD=1
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        echo "Unknown option: $1" >&2
        usage
        exit 1
        ;;
    esac
  done
}

main() {
  parse_args "$@"
  ensure_arch
  install_packages
  prepare_env_file
  prepare_upload_dir
  bootstrap_go_modules
  build_binary
  log "Setup complete. Configure ${ENV_FILE} and run 'make run' when ready."
}

main "$@"
