package fanout

import "github.com/char2cs/crowbar/api/internal/domain/event"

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
	Parsed    func() (
		event.Fact,
		error,
	)

	Replaceable bool
	Merged      bool
}
