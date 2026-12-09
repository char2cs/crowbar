package branchout

import "fmt"

const (
	cutAction   = "git.branch-out-cut"
	retryAction = "git.branch-out-retry"
	branchParam = "branch"

	textBecoming  = "Becoming a branch after this turn"
	textFailed    = "Making a branch failed"
	textCancelled = "Branch cancelled"
	textArrived   = "Now on branch %s — working in %s"
)

func becoming(
	branch string,
	turn string,
) Notice {
	return Notice{Text: textBecoming, Tone: ToneNeutral, TurnID: turn, Params: branchParams(branch)}
}

func arrived(
	branch string,
	path string,
	turn string,
) Notice {
	return Notice{Text: fmt.Sprintf(textArrived, branch, path), Tone: TonePositive, TurnID: turn}
}

func failed(
	branch string,
	reason string,
	turn string,
) Notice {
	return Notice{Text: textFailed + ": " + reason, Tone: ToneNegative, Action: retryAction, TurnID: turn, Params: branchParams(branch)}
}

func cancelled(turn string) Notice {
	return Notice{Text: textCancelled, Tone: ToneNeutral, TurnID: turn}
}

func branchParams(branch string) []Param {
	return []Param{{Key: branchParam, Value: branch}}
}

func branchOf(notice Notice) string {
	for _, param := range notice.Params {
		if param.Key == branchParam {
			return param.Value
		}
	}
	return ""
}
