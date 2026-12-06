package store

type IdempotencyBegin struct {
	State  IdempotencyState
	Result []byte
}
