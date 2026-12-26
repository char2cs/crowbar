package turn

const (
	PersistsStart = "turn_start"
	PersistsEnd   = "turn_end"
)

type Started struct {
	RequestID      string `json:"requestId,omitempty"`
	ProviderTurnID string `json:"providerTurnId,omitempty"`
	RunnerID       string `json:"runnerId,omitempty"`
	Provider       string `json:"provider,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
	Persists       string `json:"persists,omitempty"`
}
