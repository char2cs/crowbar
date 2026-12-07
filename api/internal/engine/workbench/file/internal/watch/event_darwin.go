//go:build darwin && cgo

package watch

type event struct {
	Name string
	Op   op
}
