#!/bin/sh
set -eu

. /etc/swift-lab/require-passwords.sh
require_passwords NATS_CORE_PASSWORD NATS_INTELLIGENCE_PASSWORD NATS_PAYMENTS_PASSWORD \
  NATS_REALTIME_PASSWORD

exec nats-server --config /etc/nats/nats.conf
