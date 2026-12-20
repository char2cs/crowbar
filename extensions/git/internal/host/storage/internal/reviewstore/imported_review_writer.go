package reviewstore

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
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
