package main

import "io"

type emitter struct {
	record func(out io.Writer, row map[string]string) error
	table  func(out io.Writer, rows []map[string]string) error
}
