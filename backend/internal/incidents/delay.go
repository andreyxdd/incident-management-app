package incidents

import (
	"math/rand/v2"
	"os"
	"time"
)

// ponytail: demo-only latency; set INCIDENTS_ARTIFICIAL_DELAY=1 in demo stack
func maybeArtificialDelay() {
	if os.Getenv("INCIDENTS_ARTIFICIAL_DELAY") != "1" {
		return
	}
	time.Sleep(time.Duration(5+rand.IntN(6)) * time.Second)
}
