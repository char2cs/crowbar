package reparent

type Request struct {
	Space          string
	Key            string
	ToOwnedKey     string
	IdempotencyKey string
}
