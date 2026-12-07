package migrate

type fault struct {
	reason HaltReason
	step   Step
	cause  error
}

func (f *fault) Error() string {
	return haltMessage(f.reason, f.step, f.cause)
}

func (f *fault) Unwrap() error {
	return f.cause
}
