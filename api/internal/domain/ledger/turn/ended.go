package turn

const (
	ReasonStopped      = "stopped"
	ReasonProviderIdle = "provider_idle"
	ReasonSuperseded   = "superseded_by_prompt"
	ReasonTurnFailed   = "turn_failed"
)

type Ended struct {
	Status         string `json:"status"`
	Reason         string `json:"reason,omitempty"`
	RunnerID       string `json:"runnerId,omitempty"`
	Effort         string `json:"effort,omitempty"`
	Diff           string `json:"diff,omitempty"`
	ProviderTurnID string `json:"providerTurnId,omitempty"`
	TakeBack       string `json:"takeBack,omitempty"`
}
