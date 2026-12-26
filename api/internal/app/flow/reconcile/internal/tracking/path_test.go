package tracking_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func fsFact(
	target string,
) event.Fact {
	return event.Fact{Name: event.FsChanged, Target: target}
}

func TestDetachWhenPathIsGone(t *testing.T) {
	user, err := domainfolder.New("mine", spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Path = "/work/mine"
	detached := ownedFolder(t, "old", "/work/old", domainfolder.Ready())
	detached.Detached = true
	tests := []struct {
		name       string
		folder     domainfolder.Folder
		present    bool
		target     string
		wantDetach []string
	}{
		{
			name:       "a ready folder whose path is gone is detached",
			folder:     ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()),
			target:     "wt",
			wantDetach: []string{"wt"},
		},
		{
			name:    "a folder whose path is still there is kept",
			folder:  ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()),
			present: true,
			target:  "wt",
		},
		{
			name:   "a busy folder is never detached",
			folder: ownedFolder(t, "wt", "/work/wt", domainfolder.Busy("op1")),
			target: "wt",
		},
		{
			name:   "a failed folder is never detached",
			folder: ownedFolder(t, "wt", "/work/wt", domainfolder.Failed("timed out")),
			target: "wt",
		},
		{name: "a user folder is never detached", folder: user, target: "mine"},
		{name: "a folder already detached is left alone", folder: detached, target: "old"},
		{
			name:   "a folder with no path is left alone",
			folder: ownedFolder(t, "wt", "", domainfolder.Ready()),
			target: "wt",
		},
		{
			name:   "a signal for another target touches nothing",
			folder: ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()),
			target: "elsewhere",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf(tc.folder))
			r.paths.present[tc.folder.Path] = tc.present

			require.NoError(t, r.deliver(t, fsFact(tc.target)))

			assert.Equal(t, tc.wantDetach, r.folders.detached)
		})
	}
}

func TestDetachWhenPathIsGoneReportsSpaceListFailure(t *testing.T) {
	bus := &fakeBus{}
	flow := tracking.New(bus, nil, detachmentFake{fakeSpaces: fakeSpaces{err: errors.New("boom")}}, nil, nil, nil, nil)
	require.NoError(t, flow.Start(t.Context()))

	assert.Error(t, bus.handler(t.Context(), fsFact("wt")))
}

func TestDetachWhenPathIsGoneReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		setup func(r *rig)
	}{
		{name: "tree read", setup: func(r *rig) { r.folders.treeErr = boom }},
		{name: "stat", setup: func(r *rig) { r.paths.err = boom }},
		{name: "detach", setup: func(r *rig) { r.folders.detachErr = boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())))
			tc.setup(&r)

			assert.Error(t, r.deliver(t, fsFact("wt")))
		})
	}
}

func TestDetachGone(t *testing.T) {
	user, err := domainfolder.New("mine", spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Path = "/work/mine"
	layout := treeOf(
		ownedFolder(t, "gone", "/work/gone", domainfolder.Ready()),
		ownedFolder(t, "here", "/work/here", domainfolder.Ready()),
		ownedFolder(t, "busy", "/work/busy", domainfolder.Busy("op1")),
		ownedFolder(t, "failed", "/work/failed", domainfolder.Failed("timed out")),
		user,
	)
	r := newRig(t, layout)
	r.paths.present["/work/here"] = true

	require.NoError(t, r.flow.DetachGone(t.Context()))

	assert.Equal(t, []string{"gone"}, r.folders.detached)
}

func TestDetachGoneLeavesAFolderItCannotStat(t *testing.T) {
	r := newRig(t, treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())))
	r.paths.err = errors.New("boom")

	require.NoError(t, r.flow.DetachGone(t.Context()))

	assert.Empty(t, r.folders.detached)
}

func TestDetachGoneReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		setup func(r *rig)
	}{
		{name: "tree read", setup: func(r *rig) { r.folders.treeErr = boom }},
		{name: "detach", setup: func(r *rig) { r.folders.detachErr = boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())))
			tc.setup(&r)

			require.ErrorIs(t, r.flow.DetachGone(t.Context()), boom)
		})
	}
}

func TestDetachGoneReportsSpaceListFailure(t *testing.T) {
	boom := errors.New("boom")
	flow := tracking.New(&fakeBus{}, nil, detachmentFake{fakeSpaces: fakeSpaces{err: boom}}, nil, nil, nil, nil)

	require.ErrorIs(t, flow.DetachGone(t.Context()), boom)
}
