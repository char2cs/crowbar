package subagent

type Event struct {
	ID, AgentType, Title, Status, Result string
	Usage                                *Usage
}
