package main

import (
	"fmt"
	"log"
	"time"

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

	ch := make(chan string, chanSize)

	alive.Load(ch)
	motd.Load(ch)
	speed.Load(ch)

	for {
		select {
		case msg := <-ch:
			log.Println(addTS(msg))
		}
	}
}
