package transcript

type SubagentBook struct {
	agents  map[string]Subagent
	runners map[string]string
}
