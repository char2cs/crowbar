package tool

type Server struct {
	ID      string
	Enabled bool
	Granted bool
	Tools   []Tool
}
