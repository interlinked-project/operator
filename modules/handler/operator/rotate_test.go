package operator

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/interlinked-project/operator/modules/service/operator"
)

// shared stands for the storage all operators write their count to.
type shared struct {
	mu     sync.Mutex
	counts map[string]int64
	off    map[string]bool // operators that cannot reach it
}

type view struct {
	*shared
	me string
}

func (s *shared) as(me string) view { return view{s, me} }

func (v view) Beat(_ context.Context, me string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.off[v.me] {
		return errors.New("storage unreachable")
	}
	v.counts[me]++
	return nil
}

func (v view) Count(_ context.Context, who string) (int64, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.off[v.me] {
		return 0, errors.New("storage unreachable")
	}
	return v.counts[who], nil
}

func (s *shared) cut(who string, off bool) {
	s.mu.Lock()
	s.off[who] = off
	s.mu.Unlock()
}

type roster []string

func (r roster) Operators(context.Context) ([]string, error) { return r, nil }

type member struct {
	doing, started atomic.Int32
	stop           context.CancelFunc
}

// run starts one operator and says how often it does the duty.
func run(
	t *testing.T, s *shared, me string, r roster,
) *member {
	m := &member{}
	ctx, cancel := context.WithCancel(t.Context())
	m.stop = cancel
	done := make(chan struct{})
	go func() {
		defer close(done)
		Rotate(ctx, operator.Turns{
			Me: me, Every: 5 * time.Millisecond, Missed: 3,
		}, r, s.as(me), func(ctx context.Context) {
			m.started.Add(1)
			m.doing.Add(1)
			<-ctx.Done()
			m.doing.Add(-1)
		})
	}()
	t.Cleanup(func() { cancel(); <-done })
	return m
}

func newShared() *shared {
	return &shared{counts: map[string]int64{}, off: map[string]bool{}}
}

func TestTheFirstOfTheRosterDoesTheDuty(t *testing.T) {
	s, order := newShared(), roster{"a", "b", "c"}
	a := run(t, s, "a", order)
	until(t, "a did not take the duty", func() bool {
		return a.doing.Load() == 1
	})
	b := run(t, s, "b", order)
	time.Sleep(100 * time.Millisecond)
	if b.started.Load() != 0 {
		t.Fatal("b did the duty while a was here")
	}
}

func TestTheNextOneCoversAndHandsBack(t *testing.T) {
	s, order := newShared(), roster{"a", "b"}
	b := run(t, s, "b", order)
	a := run(t, s, "a", order)
	until(t, "a did not take the duty", func() bool {
		return a.doing.Load() == 1
	})
	s.cut("a", true) // a no longer says it is here
	until(t, "a kept the duty", func() bool {
		return a.doing.Load() == 0
	})
	until(t, "b did not cover", func() bool { return b.doing.Load() == 1 })
	s.cut("a", false)
	until(t, "b did not hand back", func() bool { return b.doing.Load() == 0 })
	until(t, "a did not return", func() bool {
		return a.doing.Load() == 1
	})
}

func TestTheThirdCoversWhenTwoAreGone(t *testing.T) {
	s, order := newShared(), roster{"a", "b", "c"}
	a, b := run(t, s, "a", order), run(t, s, "b", order)
	c := run(t, s, "c", order)
	until(t, "a did not start", func() bool {
		return a.doing.Load() == 1
	})
	a.stop()
	until(t, "b did not cover", func() bool { return b.doing.Load() == 1 })
	b.stop()
	until(t, "c did not cover", func() bool { return c.doing.Load() == 1 })
}

func TestSomeoneNotInTheRosterDoesNothing(t *testing.T) {
	s := newShared()
	x := run(t, s, "x", roster{"a", "b"})
	time.Sleep(80 * time.Millisecond)
	if x.started.Load() != 0 {
		t.Fatal("did the duty without being on the roster")
	}
}

func TestAnOperatorThatCannotBeSeenStopsItsDuty(t *testing.T) {
	s, order := newShared(), roster{"a"}
	a := run(t, s, "a", order)
	until(t, "did not start", func() bool {
		return a.doing.Load() == 1
	})
	s.cut("a", true)
	until(t, "kept the duty unseen", func() bool {
		return a.doing.Load() == 0
	})
}

func TestNeverTwoOfOurOwnAtOnce(t *testing.T) {
	s, order := newShared(), roster{"a", "b"}
	var both atomic.Bool
	var a, b atomic.Int32
	for _, who := range []struct {
		me string
		n  *atomic.Int32
	}{{"a", &a}, {"b", &b}} {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go Rotate(ctx, operator.Turns{
			Me: who.me, Every: 25 * time.Millisecond, Missed: 4,
		}, order, s.as(who.me), func(ctx context.Context) {
			who.n.Add(1)
			defer who.n.Add(-1)
			if a.Load() == 1 && b.Load() == 1 {
				both.Store(true)
			}
			<-ctx.Done()
		})
	}
	for range 6 {
		time.Sleep(300 * time.Millisecond)
		s.cut("a", true)
		time.Sleep(300 * time.Millisecond)
		s.cut("a", false)
	}
	if both.Load() {
		t.Fatal("both did the duty at once, when only a lost the storage")
	}
}

func TestAnOperatorThatCannotServeLeavesTheDutyToTheNext(t *testing.T) {
	s, order := newShared(), roster{"a", "b"}
	var fit atomic.Bool
	a := &member{}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		Rotate(ctx, operator.Turns{
			Me: "a", Every: 10 * time.Millisecond, Missed: 4,
			Fit: func(context.Context) bool { return fit.Load() },
		}, order, s.as("a"), func(ctx context.Context) {
			a.doing.Add(1)
			<-ctx.Done()
			a.doing.Add(-1)
		})
	}()
	t.Cleanup(func() { cancel(); <-done })
	b := run(t, s, "b", order)
	until(t, "b did not take it from an unfit a", func() bool {
		return b.doing.Load() == 1
	})
	if a.doing.Load() != 0 {
		t.Fatal("a did the duty while unfit")
	}
	fit.Store(true)
	until(t, "a did not take it back", func() bool {
		return a.doing.Load() == 1
	})
	until(t, "b did not hand back", func() bool {
		return b.doing.Load() == 0
	})
	fit.Store(false)
	until(t, "a kept the duty while unfit", func() bool {
		return a.doing.Load() == 0
	})
	until(t, "b did not cover again", func() bool {
		return b.doing.Load() == 1
	})
}
