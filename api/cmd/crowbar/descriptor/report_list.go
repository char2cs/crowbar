package descriptor

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type reportList []descriptor.Report

func (l reportList) OK() bool {
	return !slices.ContainsFunc(l, func(r descriptor.Report) bool { return !r.OK() })
}
