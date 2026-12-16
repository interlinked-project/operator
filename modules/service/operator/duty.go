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

// Roster says who may do the duty, in the order they take it.
type Roster interface {
	Operators(ctx context.Context) ([]string, error)
}

// Beats is where operators say they are here. Nothing is shared but this:
// no clock, no address of another operator.
type Beats interface {
	// Beat says that operator me is here. The count it keeps rises each time.
	Beat(ctx context.Context, me string) error
	// Count is the count an operator last left, 0 when it left none.
	Count(ctx context.Context, who string) (int64, error)
}

// Turns says who this operator is and how long it takes others to be missed.
type Turns struct {
	Me     string
	Every  time.Duration // how often it says it is here and looks at others
	Missed int           // looks without a new count before it is missed
	// Fit says whether this operator can do the duty right now, for example
	// that its public address answers. An operator that is not fit does not
	// say it is here, so the next one takes the duty. Nil means always fit.
	Fit func(ctx context.Context) bool
}

// DefaultTurns looks every 5 seconds and misses an operator after 4 looks.
func DefaultTurns(me string) Turns {
	return Turns{Me: me, Every: 5 * time.Second, Missed: 4}
}
