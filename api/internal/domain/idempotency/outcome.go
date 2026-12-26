package idempotency

type Outcome struct {
	State  State
	Result []byte
}
