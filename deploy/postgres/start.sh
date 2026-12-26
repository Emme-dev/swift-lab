#!/bin/sh
set -eu

. /etc/swift-lab/require-passwords.sh
require_passwords POSTGRES_PASSWORD \
  DB_CORE_OWNER_PASSWORD DB_CORE_PASSWORD \
  DB_INTELLIGENCE_OWNER_PASSWORD DB_INTELLIGENCE_PASSWORD \
  DB_PAYMENTS_OWNER_PASSWORD DB_PAYMENTS_PASSWORD

exec docker-entrypoint.sh postgres
