package main

//go:generate make bindings

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/export"
)

var _ = export.Bind(guest.NewRouter(guest.Routes{}))

func main() {}
