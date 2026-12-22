package input

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
)

type ViewedValues struct {
	Target
	Mark  []change.ViewedMark `json:"mark"`
	Clear []string            `json:"clear"`
}
