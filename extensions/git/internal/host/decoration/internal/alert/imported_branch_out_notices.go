package alert

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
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

func (n importedBranchOutNotices) Get(thread string) (
	value domainnotice.Notice,
	found bool,
	err error,
) {
	for _, item := range n.store.Get(types.TargetThread(thread), surfaceNotices) {
		if wire := item.Notice(); wire != nil {
			return branchOutNoticeOf(noticeOf(*wire)), true, nil
		}
	}
	return domainnotice.Notice{}, false, nil
}
