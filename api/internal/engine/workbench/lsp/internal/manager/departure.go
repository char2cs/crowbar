package manager

type departure[S Server] struct {
	srv     S
	vacated bool
	notify  func(cwd string)
}
