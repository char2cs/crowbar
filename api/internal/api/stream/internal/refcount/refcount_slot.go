package refcount

type refcountSlot struct {
	holders int
	started chan struct{}
	err     error
}
