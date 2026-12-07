package migration

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOwnerOnlyWalk_SkipsOnlyPermissionErrors(t *testing.T) {
	other := errors.New("disk on fire")
	tests := []struct {
		name            string
		errs            []error
		wantErr         error
		wantUnreachable int64
		wantFirst       string
	}{
		{name: "permission is counted", errs: []error{fs.ErrPermission, fs.ErrPermission}, wantUnreachable: 2, wantFirst: "a"},
		{name: "other errors pass through", errs: []error{other}, wantErr: other},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, got := skipAll(tt.errs)

			require.ErrorIs(t, got, tt.wantErr)
			assert.Equal(t, tt.wantUnreachable, w.unreachable)
			assert.Equal(t, tt.wantFirst, w.firstUnreachable)
		})
	}
}

func skipAll(
	errs []error,
) (
	w ownerOnlyWalk,
	last error,
) {
	for i, err := range errs {
		last = w.skip(string(rune('a'+i)), err)
	}
	return w, last
}
