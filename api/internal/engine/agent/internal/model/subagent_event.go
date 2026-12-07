package model

type SubagentEvent struct {
	ID, AgentType, Title, Status, Result string
	Usage                                *SubagentUsage
}
