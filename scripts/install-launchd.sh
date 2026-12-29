#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

LABEL="${LABEL:-com.starry-s.reset-magic-trackpad}"
CHECK_INTERVAL_SECONDS="${CHECK_INTERVAL_SECONDS:-60}" # Poll every 60s; exits in ~1ms when not due
MIN_INTERVAL="${MIN_INTERVAL:-1h}"                     # Minimum real-time interval between resets
MIN_IDLE="${MIN_IDLE:-5s}"
IDLE_TIMEOUT="${IDLE_TIMEOUT:-10m}"

PLIST_DIR="${HOME}/Library/LaunchAgents"
PLIST_PATH="${PLIST_DIR}/${LABEL}.plist"
LOG_DIR="${HOME}/Library/Logs"
LOG_PATH="${LOG_DIR}/reset-magic-trackpad.log"

TARGET_DIR="${GOBIN:-$(go env GOBIN)}"
if [[ -z "${TARGET_DIR}" ]]; then
  TARGET_DIR="$(go env GOPATH)/bin"
fi
BIN_PATH="${BIN_PATH:-${TARGET_DIR}/reset-magic-trackpad}"

# Install the latest binary to GOBIN so the LaunchAgent runs up-to-date code.
"${SCRIPT_DIR}/install.sh"

mkdir -p "${PLIST_DIR}" "${LOG_DIR}"

cat > "${PLIST_PATH}" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>${LABEL}</string>
  <key>ProgramArguments</key>
  <array>
    <string>${BIN_PATH}</string>
    <string>-mode</string>
    <string>usb</string>
    <string>-min-interval</string>
    <string>${MIN_INTERVAL}</string>
    <string>-reset-on-wake</string>
    <string>-wait-idle</string>
    <string>${MIN_IDLE}</string>
    <string>-idle-timeout</string>
    <string>${IDLE_TIMEOUT}</string>
    <string>-ignore-not-found</string>
  </array>
  <key>StartInterval</key>
  <integer>${CHECK_INTERVAL_SECONDS}</integer>
  <key>RunAtLoad</key>
  <false/>
  <key>ProcessType</key>
  <string>Background</string>
  <key>StandardOutPath</key>
  <string>${LOG_PATH}</string>
  <key>StandardErrorPath</key>
  <string>${LOG_PATH}</string>
</dict>
</plist>
EOF

plutil -lint "${PLIST_PATH}" >/dev/null

UID_NUM="$(id -u)"
launchctl bootout "gui/${UID_NUM}" "${PLIST_PATH}" 2>/dev/null || true
launchctl bootstrap "gui/${UID_NUM}" "${PLIST_PATH}"

echo "[INFO] Installed and loaded LaunchAgent: ${LABEL}"
echo "[INFO] Plist:    ${PLIST_PATH}"
echo "[INFO] Binary:   ${BIN_PATH}"
echo "[INFO] Schedule: check every ${CHECK_INTERVAL_SECONDS}s (reset on wake or every ${MIN_INTERVAL} wall-clock, waits for ${MIN_IDLE} idle)"
echo "[INFO] Logs:     ${LOG_PATH}"
echo "[INFO] Trigger manually anytime with: launchctl kickstart -k gui/${UID_NUM}/${LABEL}"
