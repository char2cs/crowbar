package bootgate

type State string

const (
	StateMigrating State = "migrating"
	StateHalted    State = "halted"
)
