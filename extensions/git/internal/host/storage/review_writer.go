package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type ReviewWriter struct {
	store client
}

func NewReviewWriter(imports Imports) ReviewWriter {
	return ReviewWriter{store: client{imports: imports}}
}

func (w ReviewWriter) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	return reviewFailure(w.store.set(key, value, cm.Some(ifRevision)))
}

func (w ReviewWriter) Delete(
	key string,
	ifRevision uint64,
) error {
	return reviewFailure(w.store.delete(key, cm.Some(ifRevision)))
}

func reviewFailure(err error) error {
	if revision, conflicted := conflictRevision(err); conflicted {
		return review.ConflictError{Revision: revision}
	}
	return err
}
