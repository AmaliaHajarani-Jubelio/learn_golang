package logger

import "github.com/AmaliaHajarani-Jubelio/learn-golang/pkg/logger"

var Log *logger.StandardLogger

func InitNewLogger(appName string) {
	Log = logger.NewStandardLogger(appName)
}
