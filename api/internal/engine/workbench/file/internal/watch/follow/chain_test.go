package follow_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

func (r *rig) links(
	targets map[string]string,
) {
	r.t.Helper()
	for link, target := range targets {
		require.NoError(r.t, os.Symlink(target, filepath.Join(r.base, link)))
	}
}

func TestTree_FindsItsFolderThroughAnyPath(t *testing.T) {
	tests := []struct {
		name   string
		root   string
		before map[string]string
		appear func(r *rig)
	}{
		{
			name:   "a link that climbs",
			root:   "in/link",
			before: map[string]string{"in/link": "../there"},
			appear: func(r *rig) { r.mkdir("there") },
		},
		{
			name:   "a link to a link",
			root:   "first",
			before: map[string]string{"first": "second", "second": "./there"},
			appear: func(r *rig) { r.mkdir("there") },
		},
		{
			name:   "links that lead in a circle until one is replaced",
			root:   "first",
			before: map[string]string{"first": "second", "second": "first"},
			appear: func(r *rig) {
				r.remove("second")
				r.mkdir("second")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			base := r.base
			r.mkdir("in")
			r.links(tt.before)
			r.root = filepath.Join(base, tt.root)
			require.NoError(t, r.follow(t).Start(t.Context()))
			assert.Empty(t, r.changes)

			tt.appear(r)

			assert.Equal(t, filechange.Created, <-r.changes)
		})
	}
}
