package transcript

type TurnEnded struct {
	Status         string `json:"status"`
	Reason         string `json:"reason,omitempty"`
	RunnerID       string `json:"runnerId,omitempty"`
	Effort         string `json:"effort,omitempty"`
	Diff           string `json:"diff,omitempty"`
	ProviderTurnID string `json:"providerTurnId,omitempty"`
}
