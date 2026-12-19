// Package alive implements a probe to show that the server is alive.

package alive

import (
	"time"
)

const interval = 15 * time.Second

func send(out chan<- string) {
	out <- "Alive"
}

func Load(out chan<- string) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				send(out)
			}
		}
	}()
}
