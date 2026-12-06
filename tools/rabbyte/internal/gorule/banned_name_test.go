package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestBannedName(t *testing.T) {
	RunPackageCases(t, gorule.BannedName, []Case{
		named("util", "package util\n", "a.go:1"),
		named("utils", "package utils\n", "a.go:1"),
		named("common", "package common\n", "a.go:1"),
		named("helpers", "package helpers\n", "a.go:1"),
		named("base", "package base\n", "a.go:1"),
		named("misc", "package misc\n", "a.go:1"),
		named("descriptive", "package vault\n"),
	})
}
