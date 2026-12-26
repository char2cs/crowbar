package exitcheck_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit/exitcheck"
)

func TestRequireOutcome(t *testing.T) {
	wrapped := errors.Join(errors.New("context"), testkit.ErrBoom)
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "no error wanted", err: nil, want: nil},
		{name: "matching sentinel", err: wrapped, want: testkit.ErrBoom},
		{name: "matching exit error", err: exitcheck.PlainExit(t), want: exitcheck.SigkillExit(t)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exitcheck.RequireOutcome(t, tc.err, tc.want)
		})
	}
}
