package provider

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Ranking map[string]agent.ProviderPreference

func (r Ranking) Compare(
	left agent.Provider,
	right agent.Provider,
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
