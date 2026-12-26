package naming_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/naming"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func named(
	name string,
	src string,
	want ...string,
) ruletest.Case {
	return ruletest.Case{Name: name, Files: map[string]string{"a.go": src}, Want: want}
}

func inDir(
	name string,
	dir string,
	src string,
	want ...string,
) ruletest.Case {
	return ruletest.Case{Name: name, Dir: dir, Files: map[string]string{"a.go": src}, Want: want}
}

func TestPackageName(t *testing.T) {
	ruletest.RunPackageCases(t, naming.PackageName, []ruletest.Case{
		named("underscore", "package my_pkg\n", "a.go:1"),
		named("uppercase", "package Vault\n", "a.go:1"),
		named("plural", "package things\n", "a.go:1"),
		named("rfc named paths", "package paths\n"),
		named("plural calls", "package calls\n", "a.go:1"),
		named("plural events", "package events\n", "a.go:1"),
		named("plural settings", "package settings\n", "a.go:1"),
		named("plural constraints", "package constraints\n", "a.go:1"),
		named("plural decorations", "package decorations\n", "a.go:1"),
		inDir("plural directory calls", "host/calls", "package call\n", "a.go:1"),
		inDir("plural directory events", "host/events", "package event\n", "a.go:1"),
		inDir("plural directory settings", "host/settings", "package setting\n", "a.go:1"),
		inDir("plural directory constraints", "host/constraints", "package constraint\n", "a.go:1"),
		inDir("plural directory decorations", "host/decorations", "package decoration\n", "a.go:1"),
		inDir("flows directory named by delivery.md and userflows.md", "tests/flows", "package flow\n"),
		inDir("hermes directory named by agents.md", "fake/hermes", "package hermesfake\n"),
		inDir("singular directory", "host/call", "package call\n"),
		inDir("rfc named paths directory", "core/paths", "package paths\n"),
		inDir("singular directory ending in s", "net/ingress", "package ingress\n"),
		named("singular ending in ss", "package ingress\n"),
		named("singular ending in us", "package bus\n"),
		named("singular ending in is", "package basis\n"),
		named("singular access", "package access\n"),
		named("singular process", "package process\n"),
		named("singular canvas", "package canvas\n"),
		named("singular alias", "package alias\n"),
		named("singular noun", "package vault\n"),
		named("allowlisted singular ending in s", "package status\n"),
		named("short name ending in s", "package fs\n"),
		named("main", "package main\n"),
	})
}
