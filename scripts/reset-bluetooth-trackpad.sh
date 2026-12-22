#!/bin/bash

set -euo pipefail

log_info() {
  echo "[INFO] $*"
}

log_error() {
  echo "[ERROR] $*" >&2
}

if ! command -v blueutil >/dev/null 2>&1; then
  log_error "blueutil is not installed. Install it with: brew install blueutil"
  exit 1
fi

# Allow passing the MAC address via first argument or TRACKPAD_MAC env var.
TRACKPAD_MAC="${1:-${TRACKPAD_MAC:-}}"
RECONNECT_DELAY="${RECONNECT_DELAY:-1.5}"
CONNECT_TIMEOUT_SECONDS="${CONNECT_TIMEOUT_SECONDS:-5}"

find_trackpad_mac() {
  # Parse paired Bluetooth devices from blueutil JSON output.
  # Prefer a currently connected trackpad; fall back to the first paired match.
  blueutil --paired --format json-pretty | awk '
    /"address"/ {
      addr = $0
      sub(/.*"address" *: *"/, "", addr)
      sub(/".*/, "", addr)
    }
    /"name"/ {
      name = $0
      sub(/.*"name" *: *"/, "", name)
      sub(/".*/, "", name)
    }
    /"connected"/ {
      conn = ($0 ~ /true/) ? 1 : 0
    }
    /}/ {
      if (addr != "" && (tolower(name) ~ /trackpad|pavé tactile|panel táctil/ || name ~ /妙控板|触控板|巧控板|觸控板|トラックパッド|트랙패드|трекпад|Трекпад|แทร็คแพด|لوحة التعقب/)) {
        if (conn == 1) {
          print addr
          found = 1
          exit
        }
        if (fallback == "") {
          fallback = addr
        }
      }
      addr = ""
      name = ""
      conn = 0
    }
    END {
      if (!found && fallback != "") {
        print fallback
      }
    }
  '
}

if [[ -z "$TRACKPAD_MAC" ]]; then
  log_info "TRACKPAD_MAC is not set; auto-detecting paired Magic Trackpad..."
  TRACKPAD_MAC="$(find_trackpad_mac)"
  if [[ -z "$TRACKPAD_MAC" ]]; then
    log_error "No paired Magic Trackpad found. Set TRACKPAD_MAC or pass the MAC address as an argument."
    exit 1
  fi
  log_info "Detected Magic Trackpad: $TRACKPAD_MAC"
fi

log_info "Disconnecting Magic Trackpad ($TRACKPAD_MAC)..."
blueutil --disconnect "$TRACKPAD_MAC"

sleep "$RECONNECT_DELAY"

log_info "Reconnecting Magic Trackpad ($TRACKPAD_MAC)..."
blueutil --connect "$TRACKPAD_MAC"

# Poll until Bluetooth reports the trackpad as connected or timeout expires.
elapsed=0
while [[ "$elapsed" -lt "$CONNECT_TIMEOUT_SECONDS" ]]; do
  if [[ "$(blueutil --is-connected "$TRACKPAD_MAC")" == "1" ]]; then
    log_info "Magic Trackpad reconnected successfully."
    exit 0
  fi
  sleep 1
  elapsed=$((elapsed + 1))
done

log_error "Reconnect command was sent, but Magic Trackpad ($TRACKPAD_MAC) did not report connected within ${CONNECT_TIMEOUT_SECONDS}s."
exit 1
