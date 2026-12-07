package transcript

type SessionBound struct {
	Provider  string `json:"provider"`
	SessionID string `json:"sessionId"`
	Cause     string `json:"cause"`
	Previous  string `json:"previous,omitempty"`
	From      string `json:"from,omitempty"`
	RelayID   string `json:"relayId,omitempty"`

	MCPServers []string `json:"mcpServers,omitempty"`
}
