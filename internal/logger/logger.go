package logger

import (
	"os"
	"sync"

	"github.com/sirupsen/logrus"
)

var (
	Log  *logrus.Logger
	once sync.Once
)

// Init initializes the global logger instance once.
func Init(level string) {
	once.Do(func() {
		Log = logrus.New()

		// Configure global settings
		Log.SetFormatter(&logrus.TextFormatter{FullTimestamp: true, DisableColors: false, TimestampFormat: "2006-01-02 15:04:05"})
		Log.SetLevel(logrus.DebugLevel) // ToDo: Allow override of this
		Log.SetOutput(os.Stdout)

		// Parse and set the log level
		lvl, err := logrus.ParseLevel(level)
		if err != nil {
			Log.SetLevel(logrus.InfoLevel)
		} else {
			Log.SetLevel(lvl)
		}
	})
}
