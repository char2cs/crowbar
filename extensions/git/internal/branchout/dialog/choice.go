package dialog

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/repository"
)

type Choice struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

func ChoicesOf(held repository.Held) (choices []Choice) {
	choices = make([]Choice, 0, len(held))
	for _, candidate := range held {
		choices = append(choices, Choice{Key: candidate.Key, Label: candidate.Label})
	}
	return choices
}
