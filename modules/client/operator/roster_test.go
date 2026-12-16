package operator

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/interlinked-project/cms/modules/service/cms"
	"github.com/interlinked-project/storage/modules/service/storage"
)

type ledger []cms.Appointment

func (l ledger) Operators(context.Context) ([]cms.Appointment, error) {
	return l, nil
}

type disk map[string][]storage.Record

func (d disk) Records(_ context.Context, n string) ([]storage.Record, error) {
	return slices.Clone(d[n]), nil
}

func (d disk) PutRecord(_ context.Context, n string, f storage.Record) error {
	if old := d[n]; len(old) > 0 && old[0].Rev >= f.Rev {
		return errors.New("not newer")
	}
	d[n] = []storage.Record{f}
	return nil
}

func TestTheRosterKeepsTheOrderOfAppointment(t *testing.T) {
	got, err := Roster{ledger{{Operator: "b"}, {Operator: "a"}}}.
		Operators(t.Context())
	if err != nil || !slices.Equal(got, []string{"b", "a"}) {
		t.Fatal(got, err)
	}
}

func TestEachBeatRaisesTheCount(t *testing.T) {
	b := Beats{disk{}}
	if n, err := b.Count(t.Context(), "a"); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	for want := int64(1); want <= 3; want++ {
		if err := b.Beat(t.Context(), "a"); err != nil {
			t.Fatal(err)
		}
		if n, _ := b.Count(t.Context(), "a"); n != want {
			t.Fatal(n, want)
		}
	}
	if n, _ := b.Count(t.Context(), "b"); n != 0 {
		t.Fatal("one operator's beat counted for another")
	}
}

func TestTheNameIsWhatStorageTakes(t *testing.T) {
	if got := name("GABC"); len(got) != 64 || got != name("GABC") ||
		got == name("GABD") {
		t.Fatal(got)
	}
}
