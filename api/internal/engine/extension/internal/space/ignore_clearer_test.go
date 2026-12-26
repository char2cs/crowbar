package space_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/space"
)

var errList = errors.New("list failed")

type spaces struct {
	held []domainspace.Space
	err  error
}

func (s spaces) Get(
	context.Context,
	string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{}, nil
}

func (s spaces) List(
	context.Context,
) (
	[]domainspace.Space,
	error,
) {
	return s.held, s.err
}

type folders struct {
	held []folder.Folder
	err  error
}

func (f folders) List(
	context.Context,
	extension.ID,
	string,
) (
	[]folder.Folder,
	error,
) {
	return f.held, f.err
}

type ignoreCall struct {
	space string
	key   model.FolderKey
}

type recordingIgnore struct {
	calls []ignoreCall
}

func (r *recordingIgnore) SetIgnorePatterns(
	_ context.Context,
	_ extension.ID,
	spaceID string,
	key model.FolderKey,
	_ []string,
) error {
	r.calls = append(r.calls, ignoreCall{space: spaceID, key: key})
	return nil
}

type clearCase struct {
	name    string
	spaces  spaces
	folders folders
	want    []ignoreCall
	wantErr error
}

func TestClearer_Clear(t *testing.T) {
	held := []domainspace.Space{{ID: "one"}, {ID: "two"}}
	tests := []clearCase{
		{name: "clears every owned folder of every space", spaces: spaces{held: held}, folders: folders{held: []folder.Folder{{OwnerKey: "a"}}}, want: []ignoreCall{{space: "one", key: "a"}, {space: "two", key: "a"}}},
		{name: "leaves spaces without owned folders alone", spaces: spaces{held: held}},
		{name: "a failing space listing is returned", spaces: spaces{err: errList}, wantErr: errList},
		{name: "a failing folder listing is returned", spaces: spaces{held: held}, folders: folders{err: errList}, wantErr: errList},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c clearCase) check(t *testing.T) {
	ignore := &recordingIgnore{}

	err := space.NewClearer(c.spaces, c.folders, ignore).Clear(t.Context(), "demo")

	require.ErrorIs(t, err, c.wantErr)
	require.Equal(t, c.want, ignore.calls)
}

func (f folders) ByKey(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := f.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.OwnerKey == string(key) {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (f folders) ByID(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := f.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.ID == id {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}
