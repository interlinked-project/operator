package operator

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/interlinked-project/operator/modules/service/operator"
)

// first stands for the first operator: down answers as a relay does for a
// computer that is off.
func first(t *testing.T, down *atomic.Bool) string {
	s := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request,
	) {
		if down.Load() || r.URL.Path != "/health" {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(s.Close)
	return s.URL + "/"
}

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	end := time.Now().Add(3 * time.Second)
	for ; !ok(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal(what)
		}
	}
}

func TestTheSecondOperatorCoversTheFirst(t *testing.T) {
	var down atomic.Bool
	var doing, started atomic.Int32
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		Cover(ctx, operator.Standby{
			Primary: first(t, &down), Every: 5 * time.Millisecond, Misses: 3,
		}, func(ctx context.Context) {
			started.Add(1)
			doing.Add(1)
			<-ctx.Done()
			doing.Add(-1)
		})
	}()
	time.Sleep(50 * time.Millisecond)
	if started.Load() != 0 {
		t.Fatal("did the duty while the first one answered")
	}
	down.Store(true)
	until(t, "did not take over", func() bool { return doing.Load() == 1 })
	down.Store(false)
	until(t, "did not hand back", func() bool { return doing.Load() == 0 })
	down.Store(true)
	until(t, "did not take over again", func() bool {
		return doing.Load() == 1
	})
	cancel()
	<-done
	if doing.Load() != 0 || started.Load() != 2 {
		t.Fatalf("left doing %d, started %d", doing.Load(), started.Load())
	}
}

// Another app, another duty: sending a reminder each time it is called. The
// takeover does not know what the duty is.
func TestAnyDutyCanBeCovered(t *testing.T) {
	var down atomic.Bool
	var reminders atomic.Int32
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go Cover(ctx, operator.Standby{
		Primary: first(t, &down), Every: 5 * time.Millisecond, Misses: 2,
	}, func(ctx context.Context) {
		for ctx.Err() == nil {
			reminders.Add(1)
			time.Sleep(2 * time.Millisecond)
		}
	})
	time.Sleep(40 * time.Millisecond)
	if reminders.Load() != 0 {
		t.Fatal("reminded while the first one answered")
	}
	down.Store(true)
	until(t, "did not take over", func() bool { return reminders.Load() > 0 })
}

func TestDefaultsWaitForThreeMisses(t *testing.T) {
	d := operator.DefaultStandby("http://x")
	if d.Misses != 3 || d.Every != 5*time.Second {
		t.Fatal(d)
	}
}
