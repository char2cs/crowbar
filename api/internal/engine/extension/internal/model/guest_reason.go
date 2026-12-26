package model

type GuestReason struct {
	Err  error
	Said string
}

func (g GuestReason) Error() string { return g.Err.Error() }

func (g GuestReason) Unwrap() error { return g.Err }

func (g GuestReason) Detail() string { return g.Said }
