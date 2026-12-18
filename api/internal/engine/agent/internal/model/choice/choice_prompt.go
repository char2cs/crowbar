package choice

const (
	ToolPermission = "tool_permission"

	Question = "question"

	Elicitation = "elicitation"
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

	Questions []PromptQuestion

	Schema []byte

	ToolTarget string
	ToolInput  []byte
	MCPServer  string
}
