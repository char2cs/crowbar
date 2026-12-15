package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
)

type BranchOutNotices struct {
	store client
}

func NewBranchOutNotices(imports Imports) BranchOutNotices {
	return BranchOutNotices{store: client{imports: imports}}
}

func (n BranchOutNotices) Set(
	thread string,
	value branchout.Notice,
) error {
	params := make([][2]string, 0, len(value.Params))
	for _, param := range value.Params {
		params = append(params, [2]string{param.Key, param.Value})
	}
	return notice{text: value.Text, tone: string(value.Tone), action: value.Action, turnID: value.TurnID, params: params}.set(n.store, thread)
}

func (n BranchOutNotices) Get(thread string) (
	value branchout.Notice,
	found bool,
	err error,
) {
	for _, item := range n.store.get(types.TargetThread(thread), surfaceNotices) {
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
