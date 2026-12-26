package notice

import "fmt"

const (
	CutAction   = "git.branch-out-cut"
	RetryAction = "git.branch-out-retry"
	branchParam = "branch"

	TextBecoming  = "Becoming a branch after this turn"
	textFailed    = "Making a branch failed"
	textCancelled = "Branch cancelled"
	textArrived   = "Now on branch %s — working in %s"
)

func Becoming(
	branch string,
	turn string,
) Notice {
	return Notice{Text: TextBecoming, Tone: ToneNeutral, TurnID: turn, Params: branchParams(branch)}
}

func Arrived(
	branch string,
	path string,
	turn string,
) Notice {
	return Notice{Text: fmt.Sprintf(textArrived, branch, path), Tone: TonePositive, TurnID: turn}
}

func Failed(
	branch string,
	reason string,
	turn string,
) Notice {
	return Notice{Text: textFailed + ": " + reason, Tone: ToneNegative, Action: RetryAction, TurnID: turn, Params: branchParams(branch)}
}

func Cancelled(turn string) Notice {
	return Notice{Text: textCancelled, Tone: ToneNeutral, TurnID: turn}
}

func branchParams(branch string) []Param {
	return []Param{{Key: branchParam, Value: branch}}
}

func (n Notice) In(space string) Notice {
	n.Space = space
	return n
}

func BranchOf(notice Notice) string {
	for _, param := range notice.Params {
		if param.Key == branchParam {
			return param.Value
		}
	}
	return ""
}
