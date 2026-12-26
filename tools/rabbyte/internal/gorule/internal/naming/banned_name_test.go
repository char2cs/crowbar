package naming_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/naming"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestBannedName(t *testing.T) {
	ruletest.RunPackageCases(t, naming.BannedName, []ruletest.Case{
		named("util", "package util\n", "a.go:1"),
		named("utils", "package utils\n", "a.go:1"),
		named("common", "package common\n", "a.go:1"),
		named("helpers", "package helpers\n", "a.go:1"),
		named("base", "package base\n", "a.go:1"),
		named("misc", "package misc\n", "a.go:1"),
		named("descriptive", "package vault\n"),
	})
}
