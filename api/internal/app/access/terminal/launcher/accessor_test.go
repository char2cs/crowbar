package launcher_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminallauncher "github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	workbenchterminal "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errPlacement = errors.New("placement failed")

type fakePlacement struct {
	place terminallauncher.Place
	root  string
	err   error
}

func (p fakePlacement) ThreadPlace(
	_ context.Context,
	_ string,
) (
	terminallauncher.Place,
	error,
) {
	return p.place, p.err
}

func (p fakePlacement) RowPlace(
	_ context.Context,
	_ string,
) (
	terminallauncher.Place,
	error,
) {
	return p.place, p.err
}

func (p fakePlacement) SpaceRoot(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	return p.root, p.err
}

type createCall struct {
	owner     terminal.Owner
	cwd       string
	profileID string
}

type fakeCreator struct {
	calls []createCall
	id    string
	err   error
}

func (c *fakeCreator) Create(
	_ context.Context,
	owner terminal.Owner,
	cwd string,
	profileID string,
) (
	string,
	error,
) {
	c.calls = append(c.calls, createCall{owner: owner, cwd: cwd, profileID: profileID})
	return c.id, c.err
}

func TestLauncher_CreateForThread(t *testing.T) {
	tests := []struct {
		name      string
		placement fakePlacement
		creator   *fakeCreator
		wantID    string
		wantCalls []createCall
		wantErr   error
	}{
		{
			name:      "resolves the thread cwd and owner",
			placement: fakePlacement{place: terminallauncher.Place{SpaceID: "space-1", FolderID: "folder-1", Cwd: "/work/thread"}},
			creator:   &fakeCreator{id: "session-1"},
			wantID:    "session-1",
			wantCalls: []createCall{{
				owner:     terminal.Owner{SpaceID: "space-1", ThreadID: "thread-1", FolderID: "folder-1"},
				cwd:       "/work/thread",
				profileID: "profile-1",
			}},
		},
		{
			name:      "unresolved thread creates nothing",
			placement: fakePlacement{err: errPlacement},
			creator:   &fakeCreator{id: "session-1"},
			wantErr:   errPlacement,
		},
		{
			name:      "engine failure is returned",
			placement: fakePlacement{place: terminallauncher.Place{SpaceID: "space-1", Cwd: "/work/thread"}},
			creator:   &fakeCreator{err: workbenchterminal.ErrProfileNotFound},
			wantErr:   workbenchterminal.ErrProfileNotFound,
			wantCalls: []createCall{{
				owner:     terminal.Owner{SpaceID: "space-1", ThreadID: "thread-1"},
				cwd:       "/work/thread",
				profileID: "profile-1",
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			launcher := terminallauncher.New(tt.creator, tt.placement)

			id, err := launcher.CreateForThread(context.Background(), "thread-1", "profile-1")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantID, id)
			assert.Equal(t, tt.wantCalls, tt.creator.calls)
		})
	}
}

func TestLauncher_CreateForSpace(t *testing.T) {
	tests := []struct {
		name      string
		placement fakePlacement
		creator   *fakeCreator
		wantID    string
		wantCalls []createCall
		wantErr   error
	}{
		{
			name:      "resolves the Space root with a chat-less owner",
			placement: fakePlacement{root: "/work/space"},
			creator:   &fakeCreator{id: "session-2"},
			wantID:    "session-2",
			wantCalls: []createCall{{
				owner:     terminal.Owner{SpaceID: "space-1"},
				cwd:       "/work/space",
				profileID: "profile-1",
			}},
		},
		{
			name:      "unresolved Space creates nothing",
			placement: fakePlacement{err: errPlacement},
			creator:   &fakeCreator{id: "session-2"},
			wantErr:   errPlacement,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			launcher := terminallauncher.New(tt.creator, tt.placement)

			id, err := launcher.CreateForSpace(context.Background(), "space-1", "profile-1")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantID, id)
			assert.Equal(t, tt.wantCalls, tt.creator.calls)
		})
	}
}

func TestLauncher_CreateForRow(t *testing.T) {
	tests := []struct {
		name      string
		placement fakePlacement
		wantCalls []createCall
		wantErr   error
	}{
		{
			name:      "starts in the row's directory, owned by the row",
			placement: fakePlacement{place: terminallauncher.Place{SpaceID: "space-1", FolderID: "row-1", Cwd: "/work/row"}},
			wantCalls: []createCall{{
				owner:     terminal.Owner{SpaceID: "space-1", FolderID: "row-1"},
				cwd:       "/work/row",
				profileID: "profile-1",
			}},
		},
		{
			name:      "an unresolved row creates nothing",
			placement: fakePlacement{err: errPlacement},
			wantErr:   errPlacement,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			creator := &fakeCreator{id: "session-3"}

			_, err := terminallauncher.New(creator, tt.placement).CreateForRow(context.Background(), "row-1", "profile-1")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantCalls, creator.calls)
		})
	}
}
