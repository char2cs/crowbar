package internal

type opened struct {
	name  string
	close closer
}
