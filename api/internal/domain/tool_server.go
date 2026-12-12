package domain

type ToolServer struct {
	ID      string
	Enabled bool
	Granted bool
	Tools   []Tool
}
