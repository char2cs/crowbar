package quiet

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

const (
	limitKind     = "limit"
	neverSent     = "Crowbar stopped before the message was sent."
	neverArrived  = "The message did not reach the agent."
	programEnded  = "The agent's program ended before it was done (exit code %d)."
	sessionMarked = "session_changed"
)

func ended(
	found record.Record,
	st ledger.State,
) Verdict {
	if record.StateOf(found) == record.StateFailed {
		return quietAs(background.EndFailed, found.Reason)
	}
	if lost, ok := unarrived(st); ok {
		return lost
	}
	if cut := st.Cut(); cut != "" {
		return causedBy(cut, st)
	}
	last, ok := st.LastTurn()
	if ok {
		return ofTurn(last, st)
	}
	if _, sent := st.LastPrompt(); !sent && found.Prompt != "" {
		return quietAs(background.EndInterrupted, neverSent)
	}
	return quietAs(background.EndNone, "")
}

func unarrived(
	st ledger.State,
) (
	Verdict,
	bool,
) {
	sent, ok := st.LastPrompt()
	lost := ok && sent.Status == ledgerprompt.StatusSettled && !sent.Consumed && sent.Reason != ledgerprompt.ReasonJoinedTurn
	if !lost {
		return Verdict{}, false
	}
	if last, ran := st.LastTurn(); ran && last.StartedAt.After(sent.At) {
		return Verdict{}, false
	}
	return causedBy(sent.Reason, st), true
}

func ofTurn(
	last turn.Turn,
	st ledger.State,
) Verdict {
	switch {
	case last.Status == turn.StatusDone:
		return quietAs(background.EndDone, "")
	case last.Kind == limitKind:
		return quietAs(background.EndLimit, last.Detail)
	case last.Status == turn.StatusFailed && last.Detail != "":
		return quietAs(background.EndFailed, last.Detail)
	}
	return causedBy(last.Reason, st)
}

func causedBy(
	cause string,
	st ledger.State,
) Verdict {
	switch cause {
	case "", turn.ReasonStopped, turn.ReasonSuperseded, sessionMarked, ledgerprompt.ReasonRetracted,
		agent.ExitDisplaced, agent.ExitMoved, agent.ExitRebound, agent.ExitUnviewed:
		return quietAs(background.EndStopped, "")
	case turn.ReasonTimedOut:
		return quietAs(background.EndTimedOut, "")
	case turn.ReasonExtensionOff, agent.ExitDaemonRestart:
		return quietAs(background.EndInterrupted, "")
	case ledgerprompt.ReasonDeliveryFailed, ledgerprompt.ReasonNotAcknowledged, ledgerprompt.ReasonNotStarted:
		return quietAs(background.EndFailed, neverArrived)
	}
	return ofExit(cause, st)
}

func ofExit(
	cause string,
	st ledger.State,
) Verdict {
	exit, ok := st.LastExit()
	if !ok {
		return quietAs(background.EndFailed, cause)
	}
	if cause == ledgerprompt.ReasonRunnerExited && exit.Reason != agent.ExitExited {
		return causedBy(cmp.Or(exit.Reason, agent.ExitExited), st)
	}
	return quietAs(background.EndFailed, fmt.Sprintf(programEnded, exit.ExitCode))
}

func quietAs(
	end background.End,
	reason string,
) Verdict {
	return Verdict{State: background.StateQuiet, End: end, Reason: reason}
}
