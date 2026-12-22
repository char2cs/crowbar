package invocation

import (
	"slices"

	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

type entry struct {
	turnID, name, input string
	kind, target        string
	cwd, ref            string
	phases              []string
	seq                 int64
}

func (e entry) closed() bool {
	return slices.Contains(e.phases, ledgertool.Post) || slices.Contains(e.phases, ledgertool.Fail)
}
