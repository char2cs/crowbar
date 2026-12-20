package alert

import (
	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
)

type BranchOutNotices interface {
	Set(thread string, value domainnotice.Notice) error
	Get(thread string) (value domainnotice.Notice, found bool, err error)
}

func NewBranchOutNotices(imports surface.Imports) BranchOutNotices {
	return importedBranchOutNotices{store: surface.Client{Imports: imports}}
}

func branchOutNoticeOf(decoded notice) domainnotice.Notice {
	params := make([]domainnotice.Param, 0, len(decoded.params))
	for _, param := range decoded.params {
		params = append(params, domainnotice.Param{Key: param[0], Value: param[1]})
	}
	return domainnotice.Notice{Text: decoded.text, Tone: domainnotice.Tone(decoded.tone), Action: decoded.action, TurnID: decoded.turnID, Params: params}
}
