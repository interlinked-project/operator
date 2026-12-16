// Package operator is what an app shares with the other operators that run
// the same service: one of them does a job at a time, and another does it
// while the first is down.
package operator

import (
	"context"
	"time"
)

// Duty is a job that only one operator may do at a time. It runs until ctx
// ends, and returns soon after.
type Duty func(ctx context.Context)

// Standby says whom a second operator watches, and when it takes over.
type Standby struct {
	// Primary is the first operator's public address. It answers /health
	// with 200 while it is up.
	Primary string
	Every   time.Duration // how often it is asked
	Misses  int           // how many failures in a row before taking over
}

// DefaultStandby waits for three failures, five seconds apart.
func DefaultStandby(primary string) Standby {
	return Standby{Primary: primary, Every: 5 * time.Second, Misses: 3}
}
