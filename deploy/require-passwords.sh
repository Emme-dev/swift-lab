# Loaded by the start scripts: require_passwords NAME... stops when one is missing or unsafe.
# Only letters and digits, because the values are used in configuration files and addresses.
require_passwords() {
  for name in "$@"; do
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
}
