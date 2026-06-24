package incidents

import (
	"math/rand/v2"
	"os"
	"time"
)

// ponytail: optional latency; set INCIDENTS_ARTIFICIAL_DELAY=1 for slow-fetch UX
func maybeArtificialDelay() {
	if os.Getenv("INCIDENTS_ARTIFICIAL_DELAY") != "1" {
		return
	}
	time.Sleep(time.Duration(5+rand.IntN(6)) * time.Second)
}
