// Package operator watches the first operator and does its duty in its place.
package operator

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/interlinked-project/operator/modules/service/operator"
)

// Cover watches the first operator until ctx ends, and does the duty while it
// does not answer. Only one operator may do a duty. Nothing is shared between
// them but the first one's /health. Should both do it for a moment (the line
// between them broke, not the first one), the duty must be one that the
// outside refuses to do twice.
func Cover(ctx context.Context, how operator.Standby, duty operator.Duty) {
	health := strings.TrimRight(how.Primary, "/") + "/health"
	client := &http.Client{Timeout: how.Every}
	up := func() bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, health, nil)
		if err != nil {
			return false
		}
		res, err := client.Do(req)
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == http.StatusOK
	}
	// start does the duty, and returns what ends it and waits for it to have
	// ended, so that there are never two of our own at once
	start := func() (handBack func()) {
		covering, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			duty(covering)
		}()
		return func() {
			cancel()
			<-done
		}
	}
	var handBack func() // set while we cover
	defer func() {
		if handBack != nil {
			handBack()
		}
	}()
	tick := time.NewTicker(how.Every)
	defer tick.Stop()
	for misses := 0; ; {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if up() {
			misses = 0
			if handBack != nil {
				slog.Info("the first operator answers again: handing back")
				handBack()
				handBack = nil
			}
			continue
		}
		if misses++; misses >= how.Misses && handBack == nil &&
			ctx.Err() == nil {
			slog.Warn(
				"the first operator does not answer: taking over",
				"primary",
				how.Primary,
			)
			handBack = start()
		}
	}
}
