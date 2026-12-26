package idempotency

type Begin struct {
	State  State
	Result []byte
}
