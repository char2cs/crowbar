package subagent

const (
	Start  = "start"
	Bound  = "bound"
	Resume = "resume"
	Result = "result"
	Stop   = "stop"
)

type Body struct {
	Phase       string `json:"phase"`
	SpawnToolID string `json:"spawnToolId,omitempty"`
	Type        string `json:"type,omitempty"`
	Title       string `json:"title,omitempty"`
	Status      string `json:"status,omitempty"`
	Result      string `json:"result,omitempty"`
	Usage       *Usage `json:"usage,omitempty"`
	Cause       string `json:"cause,omitempty"`
}
