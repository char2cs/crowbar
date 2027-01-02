package notice

import (
	"fmt"
	"slices"
)

const (
	CutAction       = "git.branch-out-cut"
	RetryAction     = "git.branch-out-retry"
	branchParam     = "branch"
	repositoryParam = "repository"

	TextBecoming  = "Becoming a branch after this turn"
	textFailed    = "Making a branch failed"
	textCancelled = "Branch cancelled"
	textArrived   = "Now on branch %s — working in %s"
)

func Becoming(
	wanted Wanted,
	turn string,
) Notice {
	return Notice{Text: TextBecoming, Tone: ToneNeutral, TurnID: turn, Params: paramsOf(wanted)}
}

func Arrived(
	branch string,
	path string,
	turn string,
) Notice {
	return Notice{Text: fmt.Sprintf(textArrived, branch, path), Tone: TonePositive, TurnID: turn}
}

func Failed(
	wanted Wanted,
	reason string,
	turn string,
) Notice {
	return Notice{Text: textFailed + ": " + reason, Tone: ToneNegative, Action: RetryAction, TurnID: turn, Params: paramsOf(wanted)}
}

func Cancelled(turn string) Notice {
	return Notice{Text: textCancelled, Tone: ToneNeutral, TurnID: turn}
}

func (n Notice) In(space string) Notice {
	n.Space = space
	return n
}

func WantedBy(notice Notice) Wanted {
	return Wanted{Branch: notice.param(branchParam), Repository: notice.param(repositoryParam)}
}

func paramsOf(wanted Wanted) (params []Param) {
	params = []Param{{Key: branchParam, Value: wanted.Branch}}
	if wanted.Repository == "" {
		return params
	}
	return append(params, Param{Key: repositoryParam, Value: wanted.Repository})
}

func (n Notice) param(key string) string {
	index := slices.IndexFunc(n.Params, func(param Param) bool {
		return param.Key == key
	})
	if index < 0 {
		return ""
	}
	return n.Params[index].Value
}
