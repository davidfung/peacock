package main

import (
	"fmt"
	"log"
	"time"

	"github.com/davidfung/peacock/probe"
	"github.com/davidfung/peacock/probe/alive"
	"github.com/davidfung/peacock/probe/motd"
	"github.com/davidfung/peacock/probe/speed"
)

const chanSize = 100

func addTS(msg string) string {
	msg = fmt.Sprintf("%s %s", time.Now().Format("060102:150405"), msg)
	return msg
}

func main() {
	log.SetFlags(0)
	log.Println(addTS("Welcome to Peacock!"))

	// Create the channel to receive messages from all probes.  All
	// probes share the same channel.
	ch := make(chan string, chanSize)

	// Register the probes and run them.
	probe.Register()
	probe.Run()

	alive.Load(ch)
	motd.Load(ch)
	speed.Load(ch)

	// Endless loop to collect messages and display them.  A timestamp
	// is added to every message to provide a common time reference.
	for {
		select {
		case msg := <-ch:
			log.Println(addTS(msg))
		}
	}
}
