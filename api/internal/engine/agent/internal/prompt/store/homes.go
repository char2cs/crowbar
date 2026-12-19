package store

type Homes interface {
	Home() (
		string,
		error,
	)
}
