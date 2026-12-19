package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

func countTrips(
	faults *fault.Faults,
	call fault.CallName,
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
	failure := fault.NewError(fault.KindFailed, "boom")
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
			faults := fault.NewFaults()
			faults.Inject(fault.CallStorageSet, failure, tc.times)
			expect.Equal(t, countTrips(faults, fault.CallStorageSet, tc.trips), tc.wantFails)
		})
	}
}

func TestFaultsTripIsPerCall(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallStorageSet, fault.NewError(fault.KindFull, "quota"), 1)
	expect.NoError(t, faults.Trip(fault.CallStorageGet))
	expect.Kind(t, faults.Trip(fault.CallStorageSet), fault.KindFull)
}
