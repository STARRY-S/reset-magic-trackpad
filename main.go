// Command reset-magic-trackpad resets Apple Magic Trackpads connected over USB or Bluetooth.
package main

import (
	"os"

	"github.com/STARRY-S/reset-magic-trackpad/pkg/cmd"
)

func main() {
	os.Exit(cmd.Execute(os.Args[1:]))
}
