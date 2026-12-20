package reviewstore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type ReviewWriter interface {
	Set(key string, value []byte, ifRevision uint64) error
	Delete(key string, ifRevision uint64) error
}

func NewReviewWriter(imports kv.Imports) ReviewWriter {
	return importedReviewWriter{store: kv.Client{Imports: imports}}
}

func reviewFailure(err error) error {
	if revision, conflicted := kv.ConflictRevision(err); conflicted {
		return review.ConflictError{Revision: revision}
	}
	return err
}
