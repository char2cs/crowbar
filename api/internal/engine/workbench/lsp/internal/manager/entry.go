package manager

type entry[S Server] struct {
	srv  S
	refs int
}
