package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/reviewstore"
)

type ReviewWriter = reviewstore.ReviewWriter

func NewReviewWriter(imports Imports) ReviewWriter {
	return reviewstore.NewReviewWriter(imports)
}
