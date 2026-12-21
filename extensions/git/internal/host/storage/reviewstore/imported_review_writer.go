package reviewstore

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	fault "github.com/char2cs/crowbar/extensions/git/internal/review/fault"
)

type importedReviewWriter struct {
	store kv.Client
}

func (w importedReviewWriter) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	return reviewFailure(w.store.Set(key, value, cm.Some(ifRevision)))
}

func (w importedReviewWriter) Delete(
	key string,
	ifRevision uint64,
) error {
	return reviewFailure(w.store.Delete(key, cm.Some(ifRevision)))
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
