package spawnflow

type ApiserveFailure struct {
	Cause error
}

func (e *ApiserveFailure) Error() string {
	return "lifecycle: spawn runner: api connect: " + e.Cause.Error()
}

func (e *ApiserveFailure) Unwrap() error {
	return e.Cause
}
