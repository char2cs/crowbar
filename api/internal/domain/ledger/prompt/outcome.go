package prompt

const (
	FateWaiting   = "waiting"
	FatePending   = "pending"
	FateDelivered = "delivered"
	FateConsumed  = "consumed"
	FateRetracted = "retracted"
	FateFailed    = "failed"
	FateUnknown   = "unknown"
)

type Outcome struct {
	State    string `json:"state"`
	TakeBack string `json:"takeBack,omitempty"`
}

func (p Prompt) Outcome() Outcome {
	settledBack := p.Status == StatusSettled && p.Reason == ReasonRetracted
	switch {
	case settledBack, p.Interrupted:
		return Outcome{State: FateRetracted, TakeBack: p.TakeBack}
	case p.Status == StatusPending:
		return Outcome{State: FatePending}
	case p.Status == StatusDelivered:
		return Outcome{State: FateDelivered}
	case p.Consumed:
		return Outcome{State: FateConsumed}
	}
	return Outcome{State: FateFailed}
}
