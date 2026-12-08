package provider

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Ranking map[string]domain.AgentProviderPreference

func (r Ranking) Compare(
	left domain.AgentProvider,
	right domain.AgentProvider,
) int {
	leftPref, leftStored := r[left.ID]
	rightPref, rightStored := r[right.ID]
	if leftStored && !rightStored {
		return -1
	}
	if rightStored && !leftStored {
		return 1
	}
	return cmp.Or(
		cmp.Compare(leftPref.Priority, rightPref.Priority),
		cmp.Compare(left.ID, right.ID),
	)
}
