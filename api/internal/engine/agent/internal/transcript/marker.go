package transcript

type Marker struct {
	Kind           string   `json:"kind"`
	Detail         string   `json:"detail,omitempty"`
	Records        []string `json:"records,omitempty"`
	Owner          string   `json:"owner,omitempty"`
	ProviderTurnID string   `json:"providerTurnId,omitempty"`
}
