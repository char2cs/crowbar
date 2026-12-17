package codex

type Sessions interface {
	Known(id string) bool
	Remember(id string) error
	Refuse(id string) error
}
