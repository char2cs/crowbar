package lifecycle

type Spawn struct {
	Runner    Runner
	Transport Transport
	Watch     func(runnerID string, onExit func(lost string)) bool
}
