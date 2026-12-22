#!/usr/bin/env bash

set -euo pipefail

LABEL="${LABEL:-com.starry-s.reset-magic-trackpad}"
PLIST_PATH="${HOME}/Library/LaunchAgents/${LABEL}.plist"
UID_NUM="$(id -u)"

if [[ -f "${PLIST_PATH}" ]]; then
  launchctl bootout "gui/${UID_NUM}" "${PLIST_PATH}" 2>/dev/null || true
  rm -f "${PLIST_PATH}"
  echo "[INFO] Unloaded and removed LaunchAgent: ${PLIST_PATH}"
else
  launchctl bootout "gui/${UID_NUM}/${LABEL}" 2>/dev/null || true
  echo "[INFO] LaunchAgent plist not found (already removed): ${PLIST_PATH}"
fi
