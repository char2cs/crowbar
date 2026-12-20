package storage

import (
	kv "github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/reviewstore"
)

func NewReviewWriter(imports kv.Imports) reviewstore.ReviewWriter {
	return reviewstore.NewReviewWriter(imports)
}
