package command

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) PutIcon(
	ctx context.Context,
	space string,
	owner folder.Owner,
	id string,
	image []byte,
) (
	tree.Tree,
	error,
) {
	evt, err := w.sendWithBlob(ctx, IconPut{Space: space, Owner: owner, ID: id, Image: image}, image)
	if err != nil {
		return tree.Tree{}, err
	}
	w.collect(ctx, replacedBlobs(evt))
	return evt.Aggregate.Tree()
}

func (w *Writer) sendWithBlob(
	ctx context.Context,
	cmd asynxModels.Command[store.Aggregate],
	image []byte,
) (
	asynxModels.Event[store.Aggregate],
	error,
) {
	release := w.blobs.Naming()
	defer release()
	if _, err := w.blobs.Put(image); err != nil {
		return asynxModels.Event[store.Aggregate]{}, fmt.Errorf("folder: store icon: %w", err)
	}
	return w.send(ctx, cmd)
}

func replacedBlobs(
	evt asynxModels.Event[store.Aggregate],
) (
	refs []string,
) {
	kept := blobRefs(treeOf(evt.Aggregate))
	return slices.DeleteFunc(blobRefs(treeOf(evt.PreviousAggregate)), func(ref string) bool {
		return slices.Contains(kept, ref)
	})
}

func treeOf(
	aggregate store.Aggregate,
) tree.Tree {
	layout, err := aggregate.Tree()
	if err != nil {
		return tree.Empty(aggregate.Space)
	}
	return layout
}

func blobRefs(
	layout tree.Tree,
) (
	refs []string,
) {
	for _, stored := range layout.Folders() {
		if digest, ok := store.ImageDigest(stored.Style.Icon); ok {
			refs = append(refs, blob.RefPrefix+digest)
		}
	}
	return refs
}

func (w *Writer) collect(
	ctx context.Context,
	refs []string,
) {
	for _, ref := range refs {
		err := w.blobs.Collect(ref, func(
			candidate string,
		) (
			bool,
			error,
		) {
			return w.inUse(ctx, candidate)
		})
		if err != nil {
			slog.WarnContext(ctx, "folder: collect icon blob", "ref", ref, "err", err)
		}
	}
}

func (w *Writer) inUse(
	ctx context.Context,
	ref string,
) (
	bool,
	error,
) {
	used, err := w.rows.IconRefs(ctx)
	if err != nil {
		return false, err
	}
	return slices.Contains(used, strings.TrimPrefix(ref, blob.RefPrefix)), nil
}
