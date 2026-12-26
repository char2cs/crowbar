package retractor

const (
	OutcomeRetracted   = "retracted"
	OutcomeInterrupted = "interrupted"
)

type Result struct {
	State string
	Text  string
}
