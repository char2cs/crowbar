package variant

type Streams interface {
	Subscribe(scope string) error
}
