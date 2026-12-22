package fanout

type Event struct {
	Source    string
	Seq       int64
	ID        string
	Name      string
	Space     string
	Trace     string
	Causation []string
	Payload   []byte

	Replaceable bool
}
