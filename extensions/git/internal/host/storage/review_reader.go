package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/reviewstore"
)

type (
	ReviewReader = reviewstore.ReviewReader
)

func NewReviewReader(imports Imports) ReviewReader {
	return reviewstore.NewReviewReader(imports)
}
