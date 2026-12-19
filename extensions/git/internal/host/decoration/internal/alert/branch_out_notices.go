package alert

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
)

type BranchOutNotices interface {
	Set(thread string, value domainnotice.Notice) error
	Get(thread string) (value domainnotice.Notice, found bool, err error)
}

type branchOutNotices struct {
	store surface.Client
}

func NewBranchOutNotices(imports surface.Imports) BranchOutNotices {
	return branchOutNotices{store: surface.Client{Imports: imports}}
}

func (n branchOutNotices) Set(
	thread string,
	value domainnotice.Notice,
) error {
	params := paramPairs(value.Params, func(param domainnotice.Param) [2]string { return [2]string{param.Key, param.Value} })
	return notice{text: value.Text, tone: string(value.Tone), action: value.Action, turnID: value.TurnID, params: params}.Set(n.store, thread)
}

func (n branchOutNotices) Get(thread string) (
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

func branchOutNoticeOf(decoded notice) domainnotice.Notice {
	params := make([]domainnotice.Param, 0, len(decoded.params))
	for _, param := range decoded.params {
		params = append(params, domainnotice.Param{Key: param[0], Value: param[1]})
	}
	return domainnotice.Notice{Text: decoded.text, Tone: domainnotice.Tone(decoded.tone), Action: decoded.action, TurnID: decoded.turnID, Params: params}
}
