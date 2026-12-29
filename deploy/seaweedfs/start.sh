#!/bin/sh
# One storage account per service, with only the rights in docs/ARCHITECTURE.md section 9.
set -eu

. /etc/swift-lab/require-passwords.sh
require_passwords S3_ADMIN_ACCESS_KEY_ID S3_ADMIN_SECRET_ACCESS_KEY S3_CORE_ACCESS_KEY_ID \
  S3_CORE_SECRET_ACCESS_KEY
: "${SOP_BUCKET:?Set S3_BUCKET_SOP_UPLOADS in deploy/.env}"
: "${ATTACHMENT_BUCKET:?Set S3_BUCKET_ATTACHMENTS in deploy/.env}"

# Prints one account: name, access key, secret key, actions.
account() {
  printf '{"name":"%s","credentials":[{"accessKey":"%s","secretKey":"%s"}],"actions":[%s]}' "$@"
}
read_write() {
  printf '"Read:%s","Write:%s","List:%s"' "$1" "$1" "$1"
}

accounts=/tmp/accounts.json
umask 077
{
  printf '{"identities":['
  account admin "$S3_ADMIN_ACCESS_KEY_ID" "$S3_ADMIN_SECRET_ACCESS_KEY" '"Admin"'
  printf ','
  account core "$S3_CORE_ACCESS_KEY_ID" "$S3_CORE_SECRET_ACCESS_KEY" \
    "$(read_write "$SOP_BUCKET"),$(read_write "$ATTACHMENT_BUCKET")"
  printf ']}'
} >"$accounts"
chown seaweed "$accounts"

# Only the S3 API listens on the network. The internal APIs have no sign-in, so they stay on
# loopback. Without -s3.iam=false, a service could make access keys for itself.
exec /entrypoint.sh server \
  -ip=127.0.0.1 -ip.bind=127.0.0.1 \
  -s3 -s3.ip.bind=0.0.0.0 -s3.autoCreateBucket=false \
  -s3.config="$accounts" -s3.iam=false \
  -s3.allowedOrigins=http://localhost:3000 \
  -s3.port.iceberg=0 -s3.port.lance=0 \
  -master.telemetry=false
