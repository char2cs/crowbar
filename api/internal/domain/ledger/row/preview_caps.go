package row

const (
	DetailPreview  int64 = 8 << 10
	MessagePreview int64 = 64 << 10
)

type PreviewCaps struct {
	Detail  int64
	Message int64
}

func (c PreviewCaps) Of(kind Kind) int64 {
	switch kind {
	case KindToolCall, KindTurnEnded, KindReasoning, KindSubagent:
		return c.Detail
	case KindAssistantText, KindUserMessage:
		return c.Message
	case KindTurnStarted, KindPromptSettled, KindSessionBound, KindSessionLost, KindMarker,
		KindRunnerStarted, KindRunnerExited, KindTurnFailed, KindAsk, KindAskResolved,
		KindPlan, KindMove, KindShell, KindPromptQueued, KindQueue:
		return 0
	}
	return 0
}
