package choice

const (
	KindToolPermission = "tool_permission"

	KindQuestion = "question"

	KindElicitation = "elicitation"
)

type Prompt struct {
	Kind string

	PromptID string

	ToolName string

	Title string

	Question string

	Mode string

	Multi bool

	Options []Option

	Questions []Question

	Schema []byte

	ToolTarget string
	ToolInput  []byte
	MCPServer  string
}
