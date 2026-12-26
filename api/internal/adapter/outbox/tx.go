package outbox

type Tx interface {
	Native() any
}
