//go:build darwin && cgo

package fsevents

type streamRoot struct {
	spelled string
	real    string
}
