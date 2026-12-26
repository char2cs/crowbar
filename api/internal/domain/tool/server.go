package tool

type Server struct {
	ID      string
	Enabled bool
	Granted bool
	Hermes  bool
	Tools   []Tool
}
