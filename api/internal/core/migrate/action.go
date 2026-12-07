package migrate

const Unknown int64 = -1

type Action struct {
	Kind    ActionKind
	Subject string
	Count   int64
}
