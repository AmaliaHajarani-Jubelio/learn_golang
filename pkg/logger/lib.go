package logger

import (
	"os"

	"github.com/sirupsen/logrus"
	prefixed "github.com/x-cray/logrus-prefixed-formatter"
)

type StandardLogger struct {
	*logrus.Entry
}

func NewStandardLogger(appName string) *StandardLogger {
	baseLogger := &logrus.Logger{
		Out:   os.Stderr,
		Level: logrus.DebugLevel,
		Formatter: &prefixed.TextFormatter{
			DisableColors:   false,
			TimestampFormat: "2006-01-02 15:04:05",
			FullTimestamp:   true,
			ForceFormatting: true,
		},
	}

	logger := baseLogger.WithFields(logrus.Fields{
		"app": appName,
	})

	var standardLogger = &StandardLogger{logger}
	return standardLogger
}
