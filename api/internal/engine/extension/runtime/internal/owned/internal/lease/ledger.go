package lease

type Ledger interface {
	Track(handle Handle)
	Forget(handle Handle)
}
