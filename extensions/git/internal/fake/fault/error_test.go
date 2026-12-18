package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

func TestError(t *testing.T) {
	cases := []struct {
		name         string
		failure      fault.Error
		wantText     string
		wantKind     fault.ErrorKind
		wantRevision uint64
	}{
		{
			name:     "new error carries kind and message",
			failure:  fault.NewError(fault.KindNotFound, "no thread"),
			wantText: "not-found: no thread",
			wantKind: fault.KindNotFound,
		},
		{
			name:         "conflict carries the current revision",
			failure:      fault.Conflict(7),
			wantText:     "conflict: revision 7",
			wantKind:     fault.KindConflict,
			wantRevision: 7,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := expect.Failure(t, tc.failure)
			expect.Equal(t, got.Kind, tc.wantKind)
			expect.Equal(t, got.Revision, tc.wantRevision)
			expect.Equal(t, got.Error(), tc.wantText)
		})
	}
}
