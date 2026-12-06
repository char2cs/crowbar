package codex

type Sessions interface {
	Known(id string) bool
	Remember(id string)
	Refuse(id string)
}
