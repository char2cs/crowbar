package api

import (
	_ "../app/pkg"

	_ "example.com/api/inner"
	_ "example.com/gitext/guest"
)

const (
	fixture        = "../app/panes/fixture.json"
	traversal      = "../../../tmp/elsewhere"
	innerReference = "./inner/fixture.json"
)
