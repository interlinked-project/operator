package operator

import "testing"

func TestAnOperatorSaysWhereItIsAndTakesItBack(t *testing.T) {
	p := Places{Storage: disk{}}
	if got, err := p.Address(t.Context(), "a"); got != "" || err != nil {
		t.Fatal("an address from nothing:", got, err)
	}
	if err := p.Announce(t.Context(), "a", "https://one.test"); err != nil {
		t.Fatal(err)
	}
	if got, _ := p.Address(t.Context(), "a"); got != "https://one.test" {
		t.Fatal(got)
	}
	// it moves: the newest says where it is now
	if err := p.Announce(t.Context(), "a", "https://two.test"); err != nil {
		t.Fatal(err)
	}
	if got, _ := p.Address(t.Context(), "a"); got != "https://two.test" {
		t.Fatal(got)
	}
	if got, _ := p.Address(t.Context(), "b"); got != "" {
		t.Fatal("one operator's address given for another:", got)
	}
	if err := p.Withdraw(t.Context(), "a"); err != nil {
		t.Fatal(err)
	}
	if got, _ := p.Address(t.Context(), "a"); got != "" {
		t.Fatal("an address after it was taken back:", got)
	}
}

func TestPlacesAreNotTheBeats(t *testing.T) {
	d := disk{}
	if placeName("a") == name("a") {
		t.Fatal("a place and a beat share a record")
	}
	places := Places{d}
	if err := places.Announce(t.Context(), "a", "https://x.test"); err != nil {
		t.Fatal(err)
	}
	if n, _ := (Beats{d}).Count(t.Context(), "a"); n != 0 {
		t.Fatal("an address counted as a beat")
	}
}
