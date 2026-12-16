package newthread_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

var errRoster = errors.New("roster failed")

type rosterExtensions struct {
	declares    bool
	declaresErr error
	footers     []domain.ExtensionID
	footersErr  error
}

func (e rosterExtensions) DeclaresFooter(
	_ context.Context,
	_ domain.ExtensionID,
) (
	bool,
	error,
) {
	return e.declares, e.declaresErr
}

func (e rosterExtensions) Footers(
	_ context.Context,
) (
	[]domain.ExtensionID,
	error,
) {
	return e.footers, e.footersErr
}

type rosterCase struct {
	name       string
	folder     string
	extensions rosterExtensions
	treeErr    error
	want       newthread.Contributors
	wantErr    error
}

func TestRosterOf(t *testing.T) {
	declared := []domain.ExtensionID{gitExt, "docs"}
	tests := []rosterCase{
		{
			name:       "an owner that declares a footer owns the submit",
			folder:     gitFolder,
			extensions: rosterExtensions{declares: true, footers: declared},
			want:       newthread.Contributors{Owner: gitExt, OwnerKey: "repo-key", Declared: declared},
		},
		{
			name:       "an owner without a footer is not a contributor",
			folder:     gitFolder,
			extensions: rosterExtensions{footers: declared},
			want:       newthread.Contributors{Declared: declared},
		},
		{
			name:       "a user folder has no owner",
			folder:     userDir,
			extensions: rosterExtensions{declares: true, footers: declared},
			want:       newthread.Contributors{Declared: declared},
		},
		{
			name:       "no folder has no owner",
			extensions: rosterExtensions{declares: true},
			want:       newthread.Contributors{},
		},
		{
			name:       "an unknown folder has no owner",
			folder:     "missing",
			extensions: rosterExtensions{declares: true},
			want:       newthread.Contributors{},
		},
		{name: "an unreadable tree fails", folder: gitFolder, treeErr: errRoster, wantErr: errRoster},
		{
			name:       "a failing footer check fails",
			folder:     gitFolder,
			extensions: rosterExtensions{declaresErr: errRoster},
			wantErr:    errRoster,
		},
		{name: "a failing footer list fails", folder: userDir, extensions: rosterExtensions{footersErr: errRoster}, wantErr: errRoster},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree := insertFolder(t, domainfolder.Empty(spaceID), ownedFolder(t, gitFolder, "", "repo-key", domainfolder.Ready()), 0)
			user, err := domainfolder.New(userDir, spaceID, domainfolder.UserOwner(), "")
			require.NoError(t, err)
			user.Style.Label = "Notes"
			tree = insertFolder(t, tree, user, 1)
			roster := newthread.NewRoster(placeFolders{tree: tree, err: tc.treeErr}, tc.extensions)

			got, err := roster.Of(t.Context(), spaceID, tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
