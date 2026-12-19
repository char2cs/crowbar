package alert

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
)

type BranchOutNotices interface {
	Set(thread string, value branchout.Notice) error
	Get(thread string) (value branchout.Notice, found bool, err error)
}

type branchOutNotices struct {
	store surface.Client
}

func NewBranchOutNotices(imports surface.Imports) BranchOutNotices {
	return branchOutNotices{store: surface.Client{Imports: imports}}
}

func (n branchOutNotices) Set(
	thread string,
	value branchout.Notice,
) error {
	params := paramPairs(value.Params, func(param branchout.Param) [2]string { return [2]string{param.Key, param.Value} })
	return notice{text: value.Text, tone: string(value.Tone), action: value.Action, turnID: value.TurnID, params: params}.Set(n.store, thread)
}

func (n branchOutNotices) Get(thread string) (
	value branchout.Notice,
	found bool,
	err error,
) {
	for _, item := range n.store.Get(types.TargetThread(thread), surfaceNotices) {
		if wire := item.Notice(); wire != nil {
			return branchOutNoticeOf(noticeOf(*wire)), true, nil
		}
	}
	return branchout.Notice{}, false, nil
}

func branchOutNoticeOf(decoded notice) branchout.Notice {
	params := make([]branchout.Param, 0, len(decoded.params))
	for _, param := range decoded.params {
		params = append(params, branchout.Param{Key: param[0], Value: param[1]})
	}
	return branchout.Notice{Text: decoded.text, Tone: branchout.Tone(decoded.tone), Action: decoded.action, TurnID: decoded.turnID, Params: params}
}
