package reviewstore

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type ReviewWriter interface {
	Set(key string, value []byte, ifRevision uint64) error
	Delete(key string, ifRevision uint64) error
}

type reviewWriter struct {
	store kv.Client
}

func NewReviewWriter(imports kv.Imports) ReviewWriter {
	return reviewWriter{store: kv.Client{Imports: imports}}
}

func (w reviewWriter) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	return reviewFailure(w.store.Set(key, value, cm.Some(ifRevision)))
}

func (w reviewWriter) Delete(
	key string,
	ifRevision uint64,
) error {
	return reviewFailure(w.store.Delete(key, cm.Some(ifRevision)))
}

func reviewFailure(err error) error {
	if revision, conflicted := kv.ConflictRevision(err); conflicted {
		return review.ConflictError{Revision: revision}
	}
	return err
}
