package sqlite

type openConfig struct {
	commitHook func(fact string)
}
