// Package util provides shared logging and parsing utilities.
package util

import (
	"os"

	"github.com/sirupsen/logrus"
)

// InitLogger configures the default logrus logger for human-friendly CLI output.
func InitLogger(debug bool) {
	logrus.SetOutput(os.Stdout)
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})
	if debug {
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
}
