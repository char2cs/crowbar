package turn

import "time"

type Turn struct {
	ID, ProviderTurnID, RunnerID, RequestID string
	Reason, Detail, Kind                    string
	Status                                  Status
	StartedAt                               time.Time
}

func (t Turn) Names(providerTurnID string) bool {
	return providerTurnID == "" || t.ProviderTurnID == "" || providerTurnID == t.ProviderTurnID
}
