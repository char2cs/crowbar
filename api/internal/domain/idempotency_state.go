package domain

type IdempotencyState int

const (
	IdempotencyReserved IdempotencyState = iota + 1
	IdempotencyPending
	IdempotencyCompleted
)
