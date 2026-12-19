package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/reviewstore"
)

type (
	ReviewReader = reviewstore.ReviewReader
	ReviewWriter = reviewstore.ReviewWriter
)

func NewReviewReader(imports Imports) ReviewReader {
	return reviewstore.NewReviewReader(imports)
}

func NewReviewWriter(imports Imports) ReviewWriter {
	return reviewstore.NewReviewWriter(imports)
}
