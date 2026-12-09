package prompt

const (
	OutcomeRetracted   = "retracted"
	OutcomeInterrupted = "interrupted"
)

type RetractResult struct {
	State string
	Text  string
}
