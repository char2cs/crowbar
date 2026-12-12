package domain

type IdempotencyOutcome struct {
	State  IdempotencyState
	Result []byte
}
