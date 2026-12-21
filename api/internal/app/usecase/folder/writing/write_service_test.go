package writing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

var errBoom = errors.New("boom")

type fakeCreates struct {
	requests []structure.CreateRequest
	omit     bool
	err      error
}

func (f *fakeCreates) Create(
	_ context.Context,
	req structure.CreateRequest,
) (
	tree.Tree,
	error,
) {
	f.requests = append(f.requests, req)
	if f.omit {
		return tree.Tree{}, f.err
	}
	created := domainfolder.Restore(
		domainfolder.Folder{ID: req.ID, Space: req.Space, Parent: req.Parent},
		domainfolder.UserOwner(),
		"",
	)
	return tree.Load(req.Space, []domainfolder.Folder{created}, nil), f.err
}

type fakeRenames struct {
	renamed []string
	err     error
}

func (f *fakeRenames) Rename(
	_ context.Context,
	_ string,
	id string,
	label string,
) error {
	f.renamed = append(f.renamed, id+"="+label)
	return f.err
}

func labelsOf(
	requests []structure.CreateRequest,
) (
	labels []string,
) {
	for _, req := range requests {
		labels = append(labels, req.Label)
	}
	return labels
}

func mintedID(
	requests []structure.CreateRequest,
) bool {
	return len(requests) == 1 && requests[0].ID != "" && requests[0].ID != "new"
}

func TestCreate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		in         writing.CreateInput
		fail       error
		want       error
		wantLabels []string
		wantMinted bool
	}{
		{name: "label is trimmed", in: writing.CreateInput{Space: "s1", ID: "new", Label: "  Notes  "}, wantLabels: []string{"Notes"}},
		{name: "id is minted when absent", in: writing.CreateInput{Space: "s1", Label: "Notes"}, wantLabels: []string{"Notes"}, wantMinted: true},
		{name: "space required", in: writing.CreateInput{Label: "a"}, want: folderargument.ErrSpaceRequired},
		{name: "label required", in: writing.CreateInput{Space: "s1", Label: "   "}, want: folderargument.ErrLabelRequired},
		{name: "index negative", in: writing.CreateInput{Space: "s1", Label: "a", Index: -1}, want: folderargument.ErrIndexInvalid},
		{name: "flow refuses", in: writing.CreateInput{Space: "s1", ID: "new", Label: "Notes"}, fail: errBoom, want: errBoom, wantLabels: []string{"Notes"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			creates := &fakeCreates{err: tc.fail}

			created, err := writing.New(creates, &fakeRenames{}).Create(context.Background(), tc.in)

			require.ErrorIs(t, err, tc.want)
			assert.Equal(t, tc.want == nil, created.ID != "")
			assert.Equal(t, tc.wantLabels, labelsOf(creates.requests))
			assert.Equal(t, tc.wantMinted, mintedID(creates.requests))
		})
	}
}

func TestCreateFailsWhenTheFolderIsMissingAfterCreate(t *testing.T) {
	t.Parallel()

	_, err := writing.New(&fakeCreates{omit: true}, &fakeRenames{}).Create(context.Background(), writing.CreateInput{Space: "s1", ID: "x", Label: "a"})

	require.Error(t, err)
}

func TestRename(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		space       string
		id          string
		label       string
		fail        error
		wantRenamed []string
		wantErr     error
	}{
		{name: "label is trimmed", space: "s1", id: "group", label: " Docs ", wantRenamed: []string{"group=Docs"}},
		{name: "blank label", space: "s1", id: "group", label: "  ", wantErr: folderargument.ErrLabelRequired},
		{name: "id required", space: "s1", label: "Docs", wantErr: folderargument.ErrIDRequired},
		{name: "space required", id: "group", label: "Docs", wantErr: folderargument.ErrSpaceRequired},
		{name: "flow refuses", space: "s1", id: "group", label: "Docs", fail: errBoom, wantRenamed: []string{"group=Docs"}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			renames := &fakeRenames{err: tc.fail}

			err := writing.New(&fakeCreates{}, renames).Rename(context.Background(), tc.space, tc.id, tc.label)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantRenamed, renames.renamed)
		})
	}
}
