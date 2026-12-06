package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func named(
	name string,
	src string,
	want ...string,
) Case {
	return Case{Name: name, Files: map[string]string{"a.go": src}, Want: want}
}

func TestPackageName(t *testing.T) {
	RunPackageCases(t, gorule.PackageName, []Case{
		named("underscore", "package my_pkg\n", "a.go:1"),
		named("uppercase", "package Vault\n", "a.go:1"),
		named("plural", "package things\n", "a.go:1"),
		named("rfc named paths", "package paths\n"),
		named("singular noun", "package vault\n"),
		named("allowlisted singular ending in s", "package status\n"),
		named("short name ending in s", "package fs\n"),
		named("main", "package main\n"),
	})
}
