package readonce

import "sync"

type answer struct {
	once sync.Once
	v    any
	err  error
}
