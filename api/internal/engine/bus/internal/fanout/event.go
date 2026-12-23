package fanout

type Event struct {
	Source    string
	Seq       int64
	ID        string
	Name      string
	Space     string
	Target    string
	Trace     string
	Causation []string
	Payload   []byte

	Replaceable bool
	Merged      bool
}
