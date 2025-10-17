package main

import (
	"github.com/AmaliaHajarani-Jubelio/learn-golang/pkg/logger"
	"github.com/robfig/cron/v3"
)

var Log *logger.StandardLogger

func init() {
	Log = logger.NewStandardLogger("simple-worker")
}

type User struct {
	Name string
	Age  int
}

func main() {
	Log.Info("Starting Cron Job Worker")

	user := User{"Jane Doe", 24}
	job := cron.New()
	if _, err := job.AddFunc("@every 10s", func() {
		Log.Infof("My Name is %s and Age %d", user.Name, user.Age)
	}); err != nil {
		Log.Errorf("An error occurred when adding job: %v", err)
	}

	job.Start()

	select {}
}
