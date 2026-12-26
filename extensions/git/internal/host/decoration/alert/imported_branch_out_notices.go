package alert

import (
	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

type importedBranchOutNotices struct {
	store surface.Client
}

func (n importedBranchOutNotices) Set(
	thread string,
	value domainnotice.Notice,
) error {
	params := paramPairs(value.Params, func(param domainnotice.Param) [2]string { return [2]string{param.Key, param.Value} })
	return notice{text: value.Text, tone: string(value.Tone), action: value.Action, turnID: value.TurnID, params: params}.Set(n.store, thread)
}

func NewBranchOutNotices(imports surface.Imports) BranchOutNotices {
	return importedBranchOutNotices{store: surface.New(imports)}
}
