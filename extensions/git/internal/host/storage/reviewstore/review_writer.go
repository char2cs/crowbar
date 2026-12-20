package reviewstore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	fault "github.com/char2cs/crowbar/extensions/git/internal/review/fault"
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
		return fault.ConflictError{Revision: revision}
	}
	return err
}
