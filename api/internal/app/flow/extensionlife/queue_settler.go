package extensionlife

type QueueSettler interface {
	Discard(
		path string,
	) error
	Quarantine(
		path string,
	) error
}
