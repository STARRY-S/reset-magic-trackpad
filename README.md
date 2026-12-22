## Re-connect Apple Magic Trackpad

A lightweight Go CLI utility to reset Apple Magic Trackpads on macOS over either **USB** or **Bluetooth**.

## Background

When an Apple Magic Trackpad remains connected to a Mac for an extended period, it can gradually suffer from input latency or become sluggish. Physically unplugging and reconnecting the cable (or reconnecting Bluetooth) restores normal responsiveness.

- **All mode (default, `-mode all` / `-mode full`)**: Resets USB first, then resets Bluetooth if a Bluetooth trackpad is connected (safely skipping Bluetooth reconnect when the trackpad is currently in USB wired mode).
- **Auto mode (`-mode auto`)**: Resets a USB-connected Magic Trackpad first; only falls back to Bluetooth if no USB trackpad is plugged in.
- **USB mode**: Sends a hardware-level USB reset signal (`libusb_reset_device`) directly to the trackpad so macOS re-enumerates it without unplugging the cable.
- **Bluetooth mode**: Shells out to `blueutil` to disconnect, wait briefly, reconnect, and verify connection status.

## Prerequisites

* macOS
* Go 1.21 or higher
* `libusb` (`brew install libusb`) for USB reset
* `blueutil` (`brew install blueutil`) for Bluetooth reset
* `golangci-lint` (`brew install golangci-lint`) for local lint verification (`make verify`)

## Development

```bash
# Show available Make targets
make help

# Run formatting, module verification, and golangci-lint
make verify

# Run unit tests with race detector
make test

# Build the reset-magic-trackpad binary
make build

# Install reset-magic-trackpad to GOBIN (defaults to $(go env GOPATH)/bin)
make install

# Install and load macOS launchd agent (USB reset every 3h when input is idle)
make install-agent

# Unload and remove macOS launchd agent
make uninstall-agent
```

## Usage

```bash
# Default (all/full mode): reset USB and also reset Bluetooth if connected
./reset-magic-trackpad

# Auto mode: try USB first, only fall back to Bluetooth if no USB trackpad is found
./reset-magic-trackpad -mode auto

# Force USB mode only
./reset-magic-trackpad -mode usb

# Force Bluetooth mode only (auto-detects paired Magic Trackpad)
./reset-magic-trackpad -mode bluetooth
# or short alias
./reset-magic-trackpad -mode bt

# List detected Apple USB devices and paired Bluetooth Magic Trackpads
./reset-magic-trackpad -list

# Override USB Product ID (defaults to known Magic Trackpad PIDs: 0x0324, 0x0265)
./reset-magic-trackpad -mode usb -pid 0x0324

# Override Bluetooth MAC address (or set TRACKPAD_MAC env var)
./reset-magic-trackpad -mode bt -mac xx-xx-xx-xx-xx-xx

# Wait until keyboard/mouse/trackpad has been idle for 5s before resetting USB
./reset-magic-trackpad -mode usb -wait-idle 5s -idle-timeout 10m -ignore-not-found

# Enable debug logging (also supported via DEBUG=1)
./reset-magic-trackpad -debug
```

## Scheduled USB Reset (macOS launchd)

To prevent USB latency from building up over long sessions, you can install a native macOS `launchd` LaunchAgent that runs `-mode usb` every 3 hours and waits until input is idle before resetting:

```bash
# Install with defaults (every 3h / 10800s, waits for 5s idle, up to 10m timeout)
make install-agent

# Or customize interval and idle settings
INTERVAL_SECONDS=7200 MIN_IDLE=10s make install-agent

# View logs
tail -f ~/Library/Logs/reset-magic-trackpad.log

# Uninstall
make uninstall-agent
```

## Project Layout

```text
.
├── main.go                          # Entry point calling pkg/cmd
├── Makefile                         # Common build/test/verify/help targets
├── .golangci.yml                    # golangci-lint v2 configuration
├── pkg/
│   ├── cmd/                         # CLI flags and mode orchestration
│   ├── usb/                         # USB reset and Apple device enumeration (gousb/libusb)
│   ├── bluetooth/                   # Bluetooth reconnect via blueutil (os/exec)
│   └── util/                        # Shared logging and parsing helpers
└── scripts/
    ├── build.sh                     # Build script
    ├── install.sh                   # Install script (go install to GOBIN)
    ├── install-launchd.sh           # Install macOS launchd LaunchAgent (every 3h when idle)
    ├── uninstall-launchd.sh         # Remove macOS launchd LaunchAgent
    ├── test.sh                      # Unit test script
    ├── verify.sh                    # Format, module, and lint verification script
    └── reset-bluetooth-trackpad.sh  # Standalone Bluetooth reconnect shell script
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
