//go:build darwin && cgo

package fsevent

type streamRoot struct {
	spelled string
	real    string
}
