package operation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func epoch() time.Time {
	return time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
}

func TestLease_Expired(t *testing.T) {
	lease := operation.NewLease(epoch())
	tests := []struct {
		name  string
		lease operation.Lease
		now   time.Time
		want  bool
	}{
		{"before the term", lease, epoch().Add(operation.DefaultLeaseTerm - time.Nanosecond), false},
		{"at the term", lease, epoch().Add(operation.DefaultLeaseTerm), true},
		{"after the term", lease, epoch().Add(operation.DefaultLeaseTerm + time.Second), true},
		{"lapsed early", lease.Lapse("Crowbar restarted"), epoch(), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.lease.Expired(tc.now))
		})
	}
}

func TestLease_Renew(t *testing.T) {
	later := epoch().Add(5 * time.Minute)
	tests := []struct {
		name      string
		lease     operation.Lease
		wantUntil time.Time
	}{
		{"live lease moves forward", operation.NewLease(epoch()), later.Add(operation.DefaultLeaseTerm)},
		{"lapsed lease stays", operation.NewLease(epoch()).Lapse("timed out"), epoch().Add(operation.DefaultLeaseTerm)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantUntil, tc.lease.Renew(later).Until)
		})
	}
}

func TestLease_Lapse(t *testing.T) {
	first := operation.NewLease(epoch()).Lapse("timed out")
	second := first.Lapse("Crowbar restarted")

	assert.True(t, first.Lapsed())
	assert.Equal(t, "timed out", second.Reason)
	assert.Equal(t, problem.Problem{Code: problem.Timeout, Message: "timed out"}, second.Problem())
}
