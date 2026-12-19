package view_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/document/internal/view"
	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

func TestOf(t *testing.T) {
	tests := []struct {
		name string
		ref  access.Ref
		want view.Ref
	}{
		{"workspace ref", access.Ref{Authority: access.AuthorityWorkspace, ThreadID: "t1", Path: "a.txt"}, view.Ref{Authority: string(access.AuthorityWorkspace), ThreadID: "t1", Path: "a.txt"}},
		{"bare path", access.Ref{Path: "a.txt"}, view.Ref{Path: "a.txt"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, view.Of(tt.ref))
		})
	}
}
