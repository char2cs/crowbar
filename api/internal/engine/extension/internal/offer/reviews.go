package offer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	waitingFailure    = "extension: waiting update of %s: %w"
	unreadableCurrent = "extension: current version cannot be read, treated as declaring nothing"
	unreadableReview  = "extension: current version cannot be read, nothing to review"
	reviewFailure     = "extension: review of %s: %w"
)

type reviews struct {
	reader    Reader
	installed registry.Registry
	logger    *slog.Logger
}

func (r *reviews) Waiting(
	ctx context.Context,
	id extension.ID,
) (
	review notice.Review[registry.Entry],
	found bool,
	err error,
) {
	held, waiting, err := r.reader.Staged(ctx, id)
	var missing fault.NotFound
	if errors.As(err, &missing) {
		return review, false, nil
	}
	if err != nil {
		return review, false, fmt.Errorf(waitingFailure, id, err)
	}
	offer, ask, _, err := r.reader.Of(waiting)
	if errors.Is(err, fs.ErrNotExist) || errors.As(err, &missing) {
		return review, false, nil
	}
	if err != nil {
		return review, false, fmt.Errorf(waitingFailure, id, err)
	}
	change, err := r.installed.Approvals.Grants().Pending(ctx, id, ask)
	if err != nil {
		return review, false, fmt.Errorf(waitingFailure, id, err)
	}
	if change.Empty() {
		return review, false, nil
	}
	current, err := r.reader.Current(held)
	if err != nil {
		r.logger.WarnContext(ctx, unreadableCurrent, "extension", id, "error", err)
	}
	review = notice.Review[registry.Entry]{Version: waiting.Version, Entry: offer.Entry, Current: current.Entry, Commands: change.Templates, Tools: change.Tools}
	if review.Digest, err = Digest(offer, ask, waiting.Version); err != nil {
		return review, false, err
	}
	review.Entry.ID = id.String()
	review.Current.ID = id.String()
	for _, capability := range change.Grants {
		review.Grants = append(review.Grants, string(capability))
	}
	return review, true, nil
}

func (r *reviews) Review(
	ctx context.Context,
	id extension.ID,
) (
	digest string,
	err error,
) {
	held, err := r.installed.Records.Find(ctx, id)
	if err != nil {
		return "", fmt.Errorf(reviewFailure, id, err)
	}
	if held == nil || held.Current.Version == "" {
		return "", nil
	}
	current := unpack.Result{ID: id, Version: held.Current.Version.String(), Digest: held.Current.Digest}
	offered, ask, _, err := r.reader.Of(current)
	if err != nil {
		r.logger.WarnContext(ctx, unreadableReview, "extension", id, "error", err)
		return "", nil
	}
	return Digest(offered, ask, current.Version)
}
