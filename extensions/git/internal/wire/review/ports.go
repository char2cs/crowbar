package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type Ports struct {
	Reader  review.Reader
	Writer  review.Writer
	Events  review.Events
	Calls   review.Calls
	Avatars review.Avatars
	Clock   review.Clock
	Names   Names
}
