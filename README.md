# Reset MacBook Magic Trackpad

A lightweight CLI utility to reset USB-connected Apple Magic Trackpads on macOS, plus a companion script for Bluetooth-connected Magic Trackpads.

## Background

When an Apple Magic Trackpad remains connected to a Mac for an extended period, it can gradually suffer from input latency or become sluggish. Physically unplugging and reconnecting the cable (or toggling Bluetooth) restores normal responsiveness.

- **USB mode (`reset-trackpad`)**: Sends a hardware-level USB reset signal (`libusb_reset_device`) directly to the trackpad so macOS re-enumerates the device without unplugging the cable.
- **Bluetooth mode (`reset-bluetooth-trackpad.sh`)**: Disconnects and reconnects the paired Magic Trackpad using `blueutil`.

## Prerequisites

* macOS
* For USB reset:
  * `libusb` (`brew install libusb`)
  * Go 1.21 or higher
* For Bluetooth reset:
  * `blueutil` (`brew install blueutil`)

## Usage

### USB Reset

Build and run:

```bash
go build -o reset-trackpad .
./reset-trackpad
```

Options:

```bash
# List all connected Apple USB devices and their Product IDs
./reset-trackpad -list

# Override the target USB Product ID (defaults to known Magic Trackpad PIDs: 0x0324, 0x0265)
./reset-trackpad -pid 0x0324

# Enable debug logging (also supported via DEBUG=1)
./reset-trackpad -debug
```

### Bluetooth Reset

```bash
# Auto-detect the paired Magic Trackpad and reconnect
./reset-bluetooth-trackpad.sh

# Or specify the Bluetooth MAC address explicitly
TRACKPAD_MAC="xx-xx-xx-xx-xx-xx" ./reset-bluetooth-trackpad.sh
# or
./reset-bluetooth-trackpad.sh xx-xx-xx-xx-xx-xx
```

## License

MIT
