package storage

import (
	kv "github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/reviewstore"
)

func NewReviewReader(imports kv.Imports) reviewstore.ReviewReader {
	return reviewstore.NewReviewReader(imports)
}

func NewReviewWriter(imports kv.Imports) reviewstore.ReviewWriter {
	return reviewstore.NewReviewWriter(imports)
}
