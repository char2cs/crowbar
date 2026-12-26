//go:build darwin && cgo

package stream

type Event struct {
	Name string
	Op   Op
}
