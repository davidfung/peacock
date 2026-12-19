// Package speed implements a probe to check internet speed.

package speed

import (
	"context"
	"fmt"
	"log"
	"time"

	ndt7 "github.com/m-lab/ndt7-client-go"
	"github.com/m-lab/ndt7-client-go/spec"
)

const interval = 1 * time.Minute

// measure runs one test and returns the last client-side speed reading in Mbps.
func measure(
	ctx context.Context,
	start func(context.Context) (<-chan spec.Measurement, error),
) (float64, error) {
	ch, err := start(ctx)
	if err != nil {
		return 0, err
	}

	var mbps float64
	for m := range ch { // channel closes when the test ends
		if m.Origin != spec.OriginClient || m.AppInfo == nil || m.AppInfo.ElapsedTime <= 0 {
			continue
		}
		// NumBytes * 8 bits / ElapsedTime microseconds = Mbit/s
		mbps = float64(m.AppInfo.NumBytes) * 8 / float64(m.AppInfo.ElapsedTime)
	}
	return mbps, nil
}

func checkSpeed(out chan<- string) {
	client := ndt7.NewClient("peacock-speed-check", "0.1.0")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	down, err := measure(ctx, client.StartDownload)
	if err != nil {
		log.Fatalf("download: %v", err)
	}
	out <- fmt.Sprintf("Download: %.1f Mbps\n", down)

	ctx2, cancel2 := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel2()
	up, err := measure(ctx2, client.StartUpload)
	if err != nil {
		log.Fatalf("upload: %v", err)
	}
	out <- fmt.Sprintf("Upload:   %.1f Mbps\n", up)
}

func Load(out chan<- string) {
	checkSpeed(out)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				checkSpeed(out)
			}
		}
	}()
}
