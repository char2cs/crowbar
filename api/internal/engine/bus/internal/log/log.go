package log

type Log struct {
	facts     Facts
	retention Retention
	spaces    Spaces
}

func New(
	facts Facts,
	retention Retention,
	spaces Spaces,
) *Log {
	return &Log{facts: facts, retention: retention, spaces: spaces}
}
