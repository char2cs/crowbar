package answer

type Delivery interface {
	Waiter
	Keep()
	Withdraw()
}
