package terminal_test

import (
	"context"
	"errors"
	"testing"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errPlacement = errors.New("placement failed")

type fakePlacement struct {
	place accessterminal.Place
	root  string
	err   error
}

func (p fakePlacement) ThreadPlace(
	_ context.Context,
	_ string,
) (
	accessterminal.Place,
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
	owner     domainterminal.Owner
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
	owner domainterminal.Owner,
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
			placement: fakePlacement{place: accessterminal.Place{SpaceID: "space-1", FolderID: "folder-1", Cwd: "/work/thread"}},
			creator:   &fakeCreator{id: "session-1"},
			wantID:    "session-1",
			wantCalls: []createCall{{
				owner:     domainterminal.Owner{SpaceID: "space-1", ThreadID: "thread-1", FolderID: "folder-1"},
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
			placement: fakePlacement{place: accessterminal.Place{SpaceID: "space-1", Cwd: "/work/thread"}},
			creator:   &fakeCreator{err: workbench.ErrProfileNotFound},
			wantErr:   workbench.ErrProfileNotFound,
			wantCalls: []createCall{{
				owner:     domainterminal.Owner{SpaceID: "space-1", ThreadID: "thread-1"},
				cwd:       "/work/thread",
				profileID: "profile-1",
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			launcher := accessterminal.NewLauncher(tt.creator, tt.placement)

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
				owner:     domainterminal.Owner{SpaceID: "space-1"},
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
			launcher := accessterminal.NewLauncher(tt.creator, tt.placement)

			id, err := launcher.CreateForSpace(context.Background(), "space-1", "profile-1")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantID, id)
			assert.Equal(t, tt.wantCalls, tt.creator.calls)
		})
	}
}
