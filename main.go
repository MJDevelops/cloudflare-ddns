package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/go-co-op/gocron/v2"
)

func main() {
	s, err := gocron.NewScheduler()
	cronDefinition := os.Getenv("CRON_DEFINITION")
	if cronDefinition == "" {
		cronDefinition = "*/5 * * * *"
	} else {
		if strings.Contains(cronDefinition, "\"") {
			cronDefinition = strings.ReplaceAll(cronDefinition, "\"", "")
		} else if strings.Contains(cronDefinition, "\\'") {
			cronDefinition = strings.ReplaceAll(cronDefinition, "\\'", "")
		}
	}

	if err != nil {
		log.Fatal(err.Error())
	}

	_, err = s.NewJob(
		gocron.CronJob(
			cronDefinition,
			false,
		),
		gocron.NewTask(
			UpdateDNS,
		),
	)

	if err != nil {
		log.Fatal(err.Error())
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
