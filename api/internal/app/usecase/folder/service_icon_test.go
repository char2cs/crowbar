package folder_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const declaredIcon = "git.change-icon"

type handOverCase struct {
	name   string
	choice usecase.IconChoice
	values string
}

func (c handOverCase) run(
	t *testing.T,
) {
	w := newWorld([]domainfolder.Folder{ownedFolder()}, nil)
	w.extensions.iconAction = declaredIcon

	err := w.usecase().Writer.ChangeIcon(context.Background(), spaceID, "repo", c.choice)

	require.NoError(t, err)
	require.Len(t, w.extensions.calls, 1)
	got := w.extensions.calls[0]
	assert.Equal(t, gitOwner, got.owner)
	assert.Equal(t, declaredIcon, got.action)
	assert.Equal(t, c.values, got.values)
	assert.Equal(t, origin.User(), got.origin)
	assert.Equal(t, spaceID, got.call.SpaceID)
	assert.Equal(t, "repo", got.call.FolderID)
	assert.Equal(t, repoKey, string(got.call.FolderKey))
}

func TestChangeIcon_HandsOverToTheOwner(t *testing.T) {
	tests := []handOverCase{
		{"built-in or emoji", usecase.IconChoice{Icon: "github"}, `{"icon":"github"}`},
		{"upload", usecase.IconChoice{Image: []byte("png")}, `{"image":"cG5n"}`},
		{"declared source", usecase.IconChoice{Source: "forge"}, `{"source":"forge"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type refusalCase struct {
	name       string
	space      string
	id         string
	choice     usecase.IconChoice
	iconAction string
	catalogue  registry.Catalogue
	actionFail error
	want       error
}

func (c refusalCase) run(
	t *testing.T,
) {
	w := newWorld([]domainfolder.Folder{ownedFolder(), userFolder("group", "")}, nil)
	w.extensions.iconAction = c.iconAction
	w.extensions.actionErr = c.actionFail
	w.extensions.catalogue = c.catalogue

	err := w.usecase().Writer.ChangeIcon(context.Background(), c.space, c.id, c.choice)

	require.ErrorIs(t, err, c.want)
}

func TestChangeIcon_CarriesTheRequestTrace(t *testing.T) {
	w := newWorld([]domainfolder.Folder{ownedFolder()}, nil)
	w.extensions.iconAction = declaredIcon
	ctx := trace.WithID(context.Background(), "trace-9")

	err := w.usecase().Writer.ChangeIcon(ctx, spaceID, "repo", usecase.IconChoice{Icon: "github"})

	require.NoError(t, err)
	assert.Equal(t, trace.ID("trace-9"), w.extensions.calls[0].call.TraceID)
}

func TestChangeIcon_Refusals(t *testing.T) {
	icon := usecase.IconChoice{Icon: "x"}
	on := catalogueOn()
	tests := []refusalCase{
		{"owner declares no icon", spaceID, "repo", icon, "", on, nil, usecase.ErrIconNotOffered},
		{"user folder has no owner to ask", spaceID, "group", icon, declaredIcon, on, nil, usecase.ErrIconNotOffered},
		{"owner off", spaceID, "repo", icon, declaredIcon, registry.Catalogue{}, nil, structure.ErrOwnerOff},
		{"unknown folder", spaceID, "ghost", icon, declaredIcon, on, nil, problem.ErrNotFound},
		{"space required", "", "repo", icon, declaredIcon, on, nil, usecase.ErrSpaceRequired},
		{"id required", spaceID, "", icon, declaredIcon, on, nil, usecase.ErrIDRequired},
		{"no choice", spaceID, "repo", usecase.IconChoice{}, declaredIcon, on, nil, usecase.ErrIconChoice},
		{"two choices", spaceID, "repo", usecase.IconChoice{Icon: "x", Source: "forge"}, declaredIcon, on, nil, usecase.ErrIconChoice},
		{"action fails", spaceID, "repo", icon, declaredIcon, on, errBoom, errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestChangeIcon_TreeFailure(t *testing.T) {
	w := newWorld(nil, nil)
	w.repo.err = errBoom

	err := w.usecase().Writer.ChangeIcon(context.Background(), spaceID, "repo", usecase.IconChoice{Icon: "x"})

	require.ErrorIs(t, err, errBoom)
}
