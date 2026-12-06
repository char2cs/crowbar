package main

const (
	keyAgentID   = "agent_id"
	keyAgentType = "agent_type"
)

type Scope struct {
	AgentID   string
	AgentType string
}

func (s Scope) Inside() bool {
	return s.AgentID != ""
}

func (s Scope) Stamp(
	payload Payload,
) Payload {
	if !s.Inside() {
		return payload
	}
	return payload.With(Payload{keyAgentID: s.AgentID, keyAgentType: s.AgentType})
}
