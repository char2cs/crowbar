package crowbar_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
)

type recorder struct {
	failed bool
}

func (r *recorder) Errorf(
	string,
	...any,
) {
	r.failed = true
}

func (r *recorder) FailNow() {
	r.failed = true
}

func TestRequireDispatchFailsWithoutMain(t *testing.T) {
	tests := []struct {
		name       string
		dispatch   string
		wantFailed bool
	}{
		{name: "no dispatch fails", dispatch: "", wantFailed: true},
		{name: "dispatch installed passes", dispatch: "1", wantFailed: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("EXTKIT_FAKE_DISPATCH", tt.dispatch)
			rec := &recorder{}
			crowbar.RequireDispatch(rec)
			require.Equal(t, tt.wantFailed, rec.failed)
		})
	}
}
