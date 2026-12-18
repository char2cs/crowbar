package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	branchoutnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
)

type BranchOutNotices struct {
	store client
}

func NewBranchOutNotices(imports Imports) BranchOutNotices {
	return BranchOutNotices{store: client{imports: imports}}
}

func (n BranchOutNotices) Set(
	thread string,
	value branchoutnotice.Notice,
) error {
	params := paramPairs(value.Params, func(param branchoutnotice.Param) [2]string { return [2]string{param.Key, param.Value} })
	return notice{text: value.Text, tone: string(value.Tone), action: value.Action, turnID: value.TurnID, params: params}.set(n.store, thread)
}

func (n BranchOutNotices) Get(thread string) (
	value branchoutnotice.Notice,
	found bool,
	err error,
) {
	for _, item := range n.store.get(types.TargetThread(thread), surfaceNotices) {
		if wire := item.Notice(); wire != nil {
			return branchOutNoticeOf(noticeOf(*wire)), true, nil
		}
	}
	return branchoutnotice.Notice{}, false, nil
}

func branchOutNoticeOf(decoded notice) branchoutnotice.Notice {
	params := make([]branchoutnotice.Param, 0, len(decoded.params))
	for _, param := range decoded.params {
		params = append(params, branchoutnotice.Param{Key: param[0], Value: param[1]})
	}
	return branchoutnotice.Notice{Text: decoded.text, Tone: branchoutnotice.Tone(decoded.tone), Action: decoded.action, TurnID: decoded.turnID, Params: params}
}
