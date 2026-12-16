package operator

import (
	"context"
	"log/slog"
	"time"

	"github.com/interlinked-project/operator/modules/service/operator"
)

// Rotate does the duty while this operator is the first of the roster that is
// here, until ctx ends. An operator is here while its count keeps rising; no
// clock is compared, so computers that disagree on the time still agree.
//
// Should two operators do the duty for a moment (the storage is slow to show
// one of them), the duty must be one that the outside refuses to take twice.
// An operator that cannot say it is here stops its duty two looks before the
// others would take it, since they cannot see it.
func Rotate(
	ctx context.Context, t operator.Turns, roster operator.Roster,
	beats operator.Beats, duty operator.Duty,
) {
	type seen struct {
		count int64
		when  time.Time // when the count last changed, by our own clock
	}
	last := map[string]seen{}
	var order []string // the last roster we could read
	var stop func()    // set while we do the duty
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	start := func() func() {
		doing, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			duty(doing)
		}()
		return func() {
			cancel()
			<-done
		}
	}
	here := func(who string, now time.Time) bool {
		count, err := beats.Count(ctx, who)
		if err != nil {
			slog.Debug("count not read", "operator", who, "error", err)
		}
		if err == nil && count > 0 {
			if s, ok := last[who]; !ok || s.count != count {
				last[who] = seen{count, now}
			}
		}
		s, ok := last[who]
		return ok && now.Sub(s.when) < t.Every*time.Duration(t.Missed)
	}
	tick := time.NewTicker(t.Every)
	defer tick.Stop()
	failed, steady := 0, 0 // beats that failed, beats in a row that did not
	// we stop two looks before the others would miss us, so that an operator
	// that loses the storage hands the duty over without overlapping
	patience := max(1, t.Missed-2)
	for {
		now := time.Now()
		fit := t.Fit == nil || t.Fit(ctx)
		switch err := error(nil); {
		case !fit:
			// not saying we are here lets the next one take the duty
			failed, steady = 0, 0
		default:
			if err = beats.Beat(ctx, t.Me); err != nil {
				failed++
				steady = 0
				slog.Warn("could not say we are here", "error", err)
			} else {
				failed = 0
				steady++
			}
		}
		if list, err := roster.Operators(ctx); err == nil {
			order = list
		} else {
			slog.Warn("roster not read; keeping the last one", "error", err)
		}
		// Taking the duty needs a few beats in a row: the one that holds it
		// has then seen us and handed it back. Keeping it needs only that we
		// are seen.
		mine := fit && (stop != nil && failed < patience ||
			stop == nil && steady >= t.Missed)
		holder := ""
		for _, who := range order {
			if who == t.Me && mine || who != t.Me && here(who, now) {
				holder = who
				break
			}
		}
		switch {
		case holder == t.Me && stop == nil && ctx.Err() == nil:
			slog.Warn("taking the duty", "operator", t.Me)
			stop = start()
		case holder != t.Me && stop != nil:
			slog.Info("handing the duty back", "to", holder)
			stop()
			stop = nil
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
