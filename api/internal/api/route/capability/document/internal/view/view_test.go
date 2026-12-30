package view_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/document/internal/view"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

func TestOf(t *testing.T) {
	tests := []struct {
		name string
		ref  documentview.Ref
		want view.Ref
	}{
		{"workspace ref", documentview.Ref{Authority: documentview.AuthorityWorkspace, ThreadID: "t1", Path: "a.txt"}, view.Ref{Authority: string(documentview.AuthorityWorkspace), ThreadID: "t1", Path: "a.txt"}},
		{"row ref", documentview.Ref{Authority: documentview.AuthorityWorkspace, FolderID: "r1", Path: "a.txt"}, view.Ref{Authority: string(documentview.AuthorityWorkspace), FolderID: "r1", Path: "a.txt"}},
		{"bare path", documentview.Ref{Path: "a.txt"}, view.Ref{Path: "a.txt"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, view.Of(tt.ref))
		})
	}
}
