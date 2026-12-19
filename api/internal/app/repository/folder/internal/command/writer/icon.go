package writer

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) PutIcon(
	ctx context.Context,
	space string,
	owner folder.Owner,
	id string,
	image []byte,
) (
	domaintree.Tree,
	error,
) {
	evt, err := w.sendWithBlob(ctx, icon.IconPut{Space: space, Owner: owner, ID: id, Image: image}, image)
	if err != nil {
		return domaintree.Tree{}, err
	}
	w.collect(ctx, replacedBlobs(evt))
	return evt.Aggregate.Tree()
}

func (w *Writer) sendWithBlob(
	ctx context.Context,
	cmd asynxModels.Command[ledger.Aggregate],
	image []byte,
) (
	asynxModels.Event[ledger.Aggregate],
	error,
) {
	release := w.blobs.Naming()
	defer release()
	if _, err := w.blobs.Put(image); err != nil {
		return asynxModels.Event[ledger.Aggregate]{}, fmt.Errorf("folder: store icon: %w", err)
	}
	return w.send(ctx, cmd)
}

func replacedBlobs(
	evt asynxModels.Event[ledger.Aggregate],
) (
	refs []string,
) {
	kept := blobRefs(treeOf(evt.Aggregate))
	return slices.DeleteFunc(blobRefs(treeOf(evt.PreviousAggregate)), func(ref string) bool {
		return slices.Contains(kept, ref)
	})
}

func treeOf(
	aggregate ledger.Aggregate,
) domaintree.Tree {
	tree, err := aggregate.Tree()
	if err != nil {
		return domaintree.Empty(aggregate.Space)
	}
	return tree
}

func blobRefs(
	tree domaintree.Tree,
) (
	refs []string,
) {
	for _, stored := range tree.Folders() {
		if digest, ok := record.ImageDigest(stored.Style.Icon); ok {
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

func (w *Writer) StoreIcon(
	image []byte,
) (
	ref string,
	err error,
) {
	if len(image) == 0 {
		return "", icon.ErrEmptyImage
	}
	release := w.blobs.Naming()
	defer release()
	if _, err = w.blobs.Put(image); err != nil {
		return "", fmt.Errorf("folder: store icon: %w", err)
	}
	return icon.IconRef(image), nil
}
