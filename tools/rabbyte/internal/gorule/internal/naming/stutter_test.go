package naming_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/naming"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestStutter(t *testing.T) {
	ruletest.RunPackageCases(t, naming.Stutter, []ruletest.Case{
		named("type", "package vault\n\ntype VaultManager struct{}\n", "a.go:3"),
		named("exact name is allowed", "package vault\n\ntype Vault struct{}\n"),
		named("func", "package vault\n\nfunc VaultOpen() {}\n", "a.go:3"),
		named("const", "package vault\n\nconst VaultMax = 1\n", "a.go:3"),
		named("unexported", "package vault\n\ntype vaultThing struct{}\n"),
		named("method", "package vault\n\nfunc (v Vault) VaultName() {}\n"),
		named("main", "package main\n\ntype MainThing struct{}\n"),
		{Name: "tests tree", Files: map[string]string{"api/tests/a.go": "package vault\n\ntype VaultCase struct{}\n"}},
		{Name: "test files", Files: map[string]string{"a_test.go": "package vault\n\ntype VaultCase struct{}\n"}},
	})
}
