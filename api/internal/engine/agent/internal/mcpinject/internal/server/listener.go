package server

type Listener interface {
	URL() (
		string,
		error,
	)
}
