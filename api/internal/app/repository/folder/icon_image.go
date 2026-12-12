package folder

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const imageIconPrefix = "image:"

func (r *Repository) Icon(
	ctx context.Context,
	space string,
	id string,
) (
	image []byte,
	err error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder: icon %s: %w", id, err)
	}
	stored, found := held.Tree.Folder(id)
	if !found {
		return nil, fmt.Errorf("folder: icon %s: %w", id, problem.ErrNotFound)
	}
	digest, hasImage := strings.CutPrefix(stored.Style.Icon, imageIconPrefix)
	if !hasImage {
		return nil, fmt.Errorf("folder: icon %s: no image: %w", id, problem.ErrNotFound)
	}
	image, err = r.blobs.Get(blob.RefPrefix + digest)
	if errors.Is(err, blob.ErrNotFound) {
		return nil, fmt.Errorf("folder: icon %s: %w", id, problem.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("folder: icon %s: %w", id, err)
	}
	return image, nil
}
