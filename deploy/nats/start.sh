#!/bin/sh
# Refuses to start with a password that is missing or that nats.conf could misread.
set -eu

for name in NATS_CORE_PASSWORD NATS_INTELLIGENCE_PASSWORD NATS_PAYMENTS_PASSWORD NATS_REALTIME_PASSWORD; do
  eval "value=\${$name:-}"
  if [ -z "$value" ]; then
    echo "Set $name in deploy/.env" >&2
    exit 1
  fi
  case "$value" in
    [!A-Za-z]* | *[!A-Za-z0-9]*)
      echo "$name must start with a letter and hold only letters and digits" >&2
      exit 1
      ;;
  esac
  if [ "${#value}" -lt 24 ]; then
    echo "$name must have at least 24 characters" >&2
    exit 1
  fi
done

exec nats-server --config /etc/nats/nats.conf
