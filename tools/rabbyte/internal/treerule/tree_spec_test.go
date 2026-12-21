package treerule_test

import (
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
)

func assertListed(
	t *testing.T,
	dir string,
) {
	t.Helper()
	if !slices.Contains(treerule.Directories(), dir) {
		t.Errorf("%q is not listed", dir)
	}
}

func assertUnlisted(
	t *testing.T,
	dir string,
) {
	t.Helper()
	if slices.Contains(treerule.Directories(), dir) {
		t.Errorf("%q is listed", dir)
	}
}

func TestDirectoriesAreCleanAndUnique(t *testing.T) {
	seen := make(map[string]bool)
	for _, dir := range treerule.Directories() {
		if dir != path.Clean(dir) || strings.HasPrefix(dir, "/") {
			t.Errorf("%q is not a clean relative path", dir)
		}
		if seen[dir] {
			t.Errorf("%q is listed twice", dir)
		}
		seen[dir] = true
	}
}

func TestDirectoriesNameTheRFCTree(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "command", dir: "cmd/crowbar"},
		{name: "engine stage", dir: "internal/engine/agent/internal/thread"},
		{name: "sub-engine stage", dir: "internal/engine/extension/broker/internal/secret"},
		{name: "repository stage", dir: "internal/app/repository/folder/internal/command"},
		{name: "wit package", dir: "wit/crowbar-extension@1"},
		{name: "witbind", dir: "tools/witbind"},
		{name: "witbind model", dir: "tools/witbind/internal/wit/model"},
		{name: "owned lease stage", dir: "internal/engine/extension/runtime/internal/owned/internal/lease"},
		{name: "flows suite", dir: "tests/flows"},
		{name: "domain root", dir: "internal/domain"},
		{name: "domain ledger value types", dir: "internal/domain/ledger"},
		{name: "domain lsp value types", dir: "internal/domain/lsp"},
		{name: "adapter ledger", dir: "internal/adapter/store/ledger"},
		{name: "migration suite", dir: "tests/migration"},
		{name: "auth middleware", dir: "internal/api/middleware/auth"},
		{name: "trace middleware", dir: "internal/api/middleware/trace"},
		{name: "workbench stage", dir: "internal/engine/workbench/file/internal/watch"},
		{name: "workbench search stage", dir: "internal/engine/workbench/search/internal/replace"},
		{name: "terminal stage kept from develop", dir: "internal/engine/workbench/terminal/internal/session"},
		{name: "lsp stage kept from develop", dir: "internal/engine/workbench/lsp/internal/semtok"},
		{name: "mcp protocol", dir: "internal/engine/mcp/internal/protocol"},
		{name: "mcp results", dir: "internal/engine/mcp/internal/result"},
		{name: "mcp images", dir: "internal/engine/mcp/internal/image"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertListed(t, test.dir)
		})
	}
}

func TestAllowedAddsOptionalLeaves(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "port of a sub-engine", dir: "internal/engine/extension/broker/port"},
		{name: "model of the bus", dir: "internal/engine/bus/internal/model"},
		{name: "generated wit interface package", dir: "internal/engine/extension/runtime/wit/fs"},
		{name: "generated wit shared abi package", dir: "internal/engine/extension/runtime/wit/abi"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertUnlisted(t, test.dir)
			assertAllowed(t, test.dir)
		})
	}
}

func TestDirectoriesOmitWhatTheRFCDoesNotName(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "plural engine", dir: "internal/engine/agents"},
		{name: "flat develop usecases", dir: "internal/app/usecases"},
		{name: "descriptors are not a package", dir: "internal/engine/agent/descriptor/descriptors"},
		{name: "workbench root", dir: "internal/engine/workbench"},
		{name: "unnamed stage", dir: "internal/engine/agent/internal/extra"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertUnlisted(t, test.dir)
		})
	}
}

func TestExcludedHoldsTheFlowsSuiteAndRetiredDirectories(t *testing.T) {
	if got := treerule.Excluded(); !slices.Equal(got, []string{"tests/flows", "internal/core/gateway/transport", "internal/testutil", "internal/testutil/migratetest", "third_party/x-vt"}) {
		t.Errorf("excluded = %v", got)
	}
}

func TestVendoredHoldsTheThirdPartyTerminal(t *testing.T) {
	if got := treerule.Vendored(); !slices.Equal(got, []string{"third_party/x-vt"}) {
		t.Errorf("vendored = %v", got)
	}
}

func assertAllowed(
	t *testing.T,
	dir string,
) {
	t.Helper()
	if !slices.Contains(treerule.Allowed(), dir) {
		t.Errorf("%q is not allowed", dir)
	}
}
