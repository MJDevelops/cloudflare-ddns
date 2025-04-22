package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-co-op/gocron/v2"
)

func main() {
	s, err := gocron.NewScheduler()

	if err != nil {

	}

	_, err = s.NewJob(
		gocron.CronJob(
			"*/5 * * * *",
			false,
		),
		gocron.NewTask(
			UpdateDNS,
		),
	)

	if err != nil {

	}

	s.Start()

	c := make(chan os.Signal, 1)
	done := make(chan bool, 1)
	signal.Notify(c, syscall.SIGTERM, os.Interrupt)
	go func() {
		for sig := range c {
			fmt.Printf("Captured %v, exiting.\n", sig)
			s.Shutdown()
			done <- true
		}
	}()
	<-done
	os.Exit(1)
}
