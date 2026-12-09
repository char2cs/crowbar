package lock

type InvalidStrategyError struct {
	Value string
}

func (e InvalidStrategyError) Error() string {
	return "lock: unknown merge strategy: " + e.Value
}
