#!/bin/sh
# Run from any directory. Never source .env or print credentials.
set -eu
cd "$(dirname "$0")/.."
if [ "$#" -ne 0 ]; then
    echo "Usage: ./scripts/setup.sh" >&2
    exit 2
fi
if ! docker compose version >/dev/null 2>&1 || ! docker info >/dev/null 2>&1; then
    echo 'Start Docker and check access to Docker Engine and Compose v2.' >&2
    exit 1
fi
if [ -n "${ADMIN_PASSWORD+x}" ]; then
    echo 'Unset ADMIN_PASSWORD first so it cannot override the local .env file.' >&2
    exit 1
fi
if [ -L .env ] || { [ -e .env ] && [ ! -f .env ]; }; then
    echo 'Expected a regular .env file.' >&2
    exit 1
fi
if [ ! -e .env ]; then
    umask 077
    secret=$(od -An -N32 -tx1 /dev/urandom | tr -d '[:space:]')
    [ "${#secret}" -eq 64 ] || exit 1
    (set -C; printf 'ADMIN_PASSWORD=%s\n' "$secret" > .env)
    unset secret
    echo 'Created a private .env file.'
else
    echo 'Keeping existing .env settings.'
fi
docker compose config --quiet
docker compose up --build -d
echo 'Panel address (HTTP):'
docker compose port quietproxy 9090
echo 'When authentication is enabled, use ADMIN_USERNAME (default admin) and ADMIN_PASSWORD from .env.'
