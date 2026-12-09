package lock

type Effect string

const (
	EffectRun  Effect = "run"
	EffectDeny Effect = "deny"
)
