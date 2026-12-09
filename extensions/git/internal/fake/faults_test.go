package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func countTrips(
	faults *fake.Faults,
	call fake.CallName,
	trips int,
) (failed int) {
	for range trips {
		if faults.Trip(call) != nil {
			failed++
		}
	}
	return failed
}

func TestFaultsTrip(t *testing.T) {
	failure := fake.NewError(fake.KindFailed, "boom")
	cases := []struct {
		name      string
		times     int
		trips     int
		wantFails int
	}{
		{name: "nothing injected never fails", times: 0, trips: 3, wantFails: 0},
		{name: "one injected fails once", times: 1, trips: 3, wantFails: 1},
		{name: "three injected fail three times", times: 3, trips: 5, wantFails: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fake.NewFaults()
			faults.Inject(fake.CallStorageSet, failure, tc.times)
			requireEqual(t, countTrips(faults, fake.CallStorageSet, tc.trips), tc.wantFails)
		})
	}
}

func TestFaultsTripIsPerCall(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallStorageSet, fake.NewError(fake.KindFull, "quota"), 1)
	requireNoError(t, faults.Trip(fake.CallStorageGet))
	requireKind(t, faults.Trip(fake.CallStorageSet), fake.KindFull)
}
