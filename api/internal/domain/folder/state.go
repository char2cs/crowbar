package folder

type State struct {
	Kind      StateKind
	Operation string
	Reason    string
}

func Ready() State {
	return State{Kind: StateReady}
}

func Busy(
	operation string,
) State {
	return State{Kind: StateBusy, Operation: operation}
}

func Failed(
	reason string,
) State {
	return State{Kind: StateFailed, Reason: reason}
}
