package transcript

type TurnStarted struct {
	RequestID      string `json:"requestId,omitempty"`
	ProviderTurnID string `json:"providerTurnId,omitempty"`
	RunnerID       string `json:"runnerId,omitempty"`
	Provider       string `json:"provider,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
	Persists       string `json:"persists,omitempty"`
}
