package stream

type refcountSlot struct {
	holders int
	started chan struct{}
	err     error
}
