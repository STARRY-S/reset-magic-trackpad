## Reset Apple Magic Trackpad

[![Go CI](https://github.com/STARRY-S/reset-magic-trackpad/actions/workflows/ci.yml/badge.svg)](https://github.com/STARRY-S/reset-magic-trackpad/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/STARRY-S/reset-magic-trackpad?include_prereleases&color=blue)](https://github.com/STARRY-S/reset-magic-trackpad/releases)
[![License: MIT](https://img.shields.io/github/license/STARRY-S/reset-magic-trackpad)](LICENSE)

Fix Apple Magic Trackpad USB and Bluetooth input lag on macOS without physically unplugging the cable.

When an Apple Magic Trackpad stays connected to a Mac for hours or days, pointer movement can gradually become sluggish or stuttery. This tool triggers the USB reset (or Bluetooth reconnect), and can run automatically in the background only while your hands are off the trackpad.

## Quick Start

### Install via Homebrew

```bash
brew install starry-s/tap/reset-magic-trackpad
```

Run a reset anytime:

```bash
reset-magic-trackpad
```

```text
INFO[2026-12-23 10:34:11] Resetting USB trackpad (05ac:0324)...
INFO[2026-12-23 10:34:11] USB trackpad reset done
```

Or enable automatic USB reset in the background:

```bash
brew services start reset-magic-trackpad
```

This runs via macOS `launchd` (no always-on background process). Every 60 seconds, it checks whether your Mac just woke from sleep or whether 1 hour has passed since the last reset. If so, it waits until your keyboard and trackpad are idle for 5 seconds, then resets USB.

## How It Works

- **USB reset (`libusb_reset_device`)**: Finds Apple Magic Trackpad USB-C (`05ac:0324`) and Magic Trackpad 2 Lightning (`05ac:0265`), then resets the USB port so macOS reconnects it cleanly (~0.2s, barely noticeable).
- **Bluetooth reconnect (`blueutil`)**: Automatically finds paired Magic Trackpads (supporting English and localized macOS names such as Chinese, Japanese, Korean, French, Spanish, and Russian), disconnects, waits briefly, reconnects, and checks the connection.
- **Auto reset on wake & timer (`kern.waketime` + `IOHIDSystem`)**: Runs through `launchd` with no long-running process (0 MB memory when idle). Checks every 60s and only resets after your Mac wakes from sleep or after 1 hour has passed. It waits until input is idle before resetting so it does not interrupt your work.
- **Local only**: No network access, no tracking, and no `sudo` needed for normal use.

## Usage

```bash
# Default (all/full mode): reset USB, and also reset Bluetooth if connected
reset-magic-trackpad

# Auto mode: try USB first; only fall back to Bluetooth if no USB trackpad is plugged in
reset-magic-trackpad -mode auto

# USB only
reset-magic-trackpad -mode usb

# Bluetooth only (auto-detects paired Magic Trackpad)
reset-magic-trackpad -mode bt

# List detected Apple USB devices and paired Bluetooth Magic Trackpads
reset-magic-trackpad -list

# Scheduled USB reset: reset after wake from sleep or every 1h, once input is idle for 5s
reset-magic-trackpad -mode usb -min-interval 1h -reset-on-wake -wait-idle 5s -idle-timeout 10m -ignore-not-found

# Override USB Product ID or Bluetooth MAC address
reset-magic-trackpad -mode usb -pid 0x0324
reset-magic-trackpad -mode bt -mac xx-xx-xx-xx-xx-xx

# Debug logging (also supported via DEBUG=1) and version info
reset-magic-trackpad -debug
reset-magic-trackpad -version
```

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-mode` | `all` | Reset mode: `all` (`full`), `auto`, `usb`, or `bluetooth` (`bt`) |
| `-list` | `false` | List detected Apple USB and/or paired Bluetooth trackpads without resetting |
| `-pid` | auto | Override USB Product ID in hex or decimal (defaults to `0x0324`, `0x0265`) |
| `-mac` | auto | Override Bluetooth MAC address (falls back to `TRACKPAD_MAC` env var or auto-detection) |
| `-delay` | `1.5s` | Wait duration between Bluetooth disconnect and reconnect |
| `-timeout` | `5s` | Timeout waiting for Bluetooth trackpad reconnection |
| `-wait-idle` | `0s` | Wait until HID input has been idle for this duration before resetting |
| `-idle-timeout` | `10m` | Maximum time to wait for idle when `-wait-idle` is set |
| `-min-interval` | `0s` | Minimum real time between scheduled resets (e.g. `1h`); skips if not due yet |
| `-reset-on-wake` | `false` | Reset automatically after macOS wakes from sleep (`kern.waketime`) |
| `-state-file` | cache dir | Path to scheduled reset state JSON (`~/Library/Caches/reset-magic-trackpad/state.json`) |
| `-ignore-not-found` | `false` | Exit `0` when no USB trackpad is connected in `-mode usb` |
| `-debug` | `false` | Enable debug logging (also enabled when `DEBUG` env var is set) |
| `-version` | `false` | Print version information and exit |

## Scheduled USB Reset (macOS launchd)

If you installed via Homebrew:

```bash
brew services start reset-magic-trackpad
brew services stop reset-magic-trackpad
tail -f "$(brew --prefix)/var/log/reset-magic-trackpad.log"
```

If you built from source, use the included `launchd` LaunchAgent scripts:

```bash
# Install and load LaunchAgent (checks every 60s; resets after wake or every 1h when idle for 5s)
make install-agent

# Customize reset interval and idle wait time
MIN_INTERVAL=30m MIN_IDLE=10s make install-agent

# Check logs
tail -f ~/Library/Logs/reset-magic-trackpad.log

# Unload and remove LaunchAgent
make uninstall-agent
```

## Build from Source

### Prerequisites

* macOS
* Go 1.21 or higher
* `libusb` (`brew install libusb`) and `pkg-config` (`brew install pkg-config`)
* `blueutil` (`brew install blueutil`) — optional, required only for Bluetooth reset
* `golangci-lint` (`brew install golangci-lint`) — optional, for `make verify`

### Commands

```bash
make help             # Show available targets
make build            # Build ./reset-magic-trackpad
make install          # Install reset-magic-trackpad to GOBIN
make test             # Run unit tests with race detector
make verify           # Run gofmt, go mod verify, and golangci-lint
```

## FAQ

**Why does Bluetooth reset say it was skipped when my trackpad is plugged in via USB?**
When an Apple Magic Trackpad is connected over USB, macOS switches it to USB HID mode and disconnects its Bluetooth link (even though System Settings still shows it as connected with battery status). In default `all` mode, once USB reset succeeds, Bluetooth reconnect is skipped cleanly instead of timing out.

**How do I check if the background `launchd` agent has run?**
Check `~/Library/Logs/reset-magic-trackpad.log` (or `$(brew --prefix)/var/log/reset-magic-trackpad.log` if using `brew services`), or run:
```bash
launchctl print "gui/$(id -u)/com.starry-s.reset-magic-trackpad" | grep -E "state|runs|last exit"
```

**What if USB reset fails with a permission or access error?**
Make sure `libusb` is installed via Homebrew and the cable is firmly connected. On some macOS setups or USB hubs, resetting the device may require running with `sudo`.

## Project Layout

```text
.
├── main.go                              # Entry point calling pkg/cmd
├── Makefile                             # Common build/install/test/verify/agent targets
├── .golangci.yml                        # golangci-lint v2 configuration
├── packaging/
│   └── homebrew/
│       └── reset-magic-trackpad.template.rb  # Homebrew Formula template (with brew services)
├── pkg/
│   ├── cmd/                             # CLI flags and mode orchestration
│   ├── usb/                             # USB reset and Apple device enumeration (gousb/libusb)
│   ├── bluetooth/                       # Bluetooth reconnect via blueutil (os/exec)
│   ├── util/                            # Logging, parsing, and macOS HID idle detection
│   └── version/                         # Build-time version metadata
└── scripts/
    ├── build.sh                         # Build script (injects version ldflags)
    ├── install.sh                       # Install script (go install to GOBIN)
    ├── install-launchd.sh               # Install macOS launchd LaunchAgent
    ├── uninstall-launchd.sh             # Remove macOS launchd LaunchAgent
    ├── test.sh                          # Unit test script
    ├── verify.sh                        # Format, module, and lint verification script
    └── reset-bluetooth-trackpad.sh      # Standalone Bluetooth reconnect shell script
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
