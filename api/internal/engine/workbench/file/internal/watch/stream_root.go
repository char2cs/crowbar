//go:build darwin && cgo

package watch

type streamRoot struct {
	spelled string
	real    string
}
