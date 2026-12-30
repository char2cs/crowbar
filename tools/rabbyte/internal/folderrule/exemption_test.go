package folderrule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
)

const flaggedVerdict = "flagged"

func TestJudgeGroupingExemptions(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want string
	}{
		{name: "domain layer", dir: "api/internal/domain"},
		{name: "core layer", dir: "api/internal/core"},
		{name: "adapter layer", dir: "api/internal/adapter"},
		{name: "engine layer", dir: "api/internal/engine"},
		{name: "app layer", dir: "api/internal/app"},
		{name: "workbench", dir: "api/internal/engine/workbench"},
		{name: "flow", dir: "api/internal/app/flow"},
		{name: "access", dir: "api/internal/app/access"},
		{name: "route", dir: "api/route"},
		{name: "route resource", dir: "api/route/resource"},
		{name: "route capability", dir: "api/route/capability"},
		{name: "route system", dir: "api/route/system"},
		{name: "api tests", dir: "api/tests"},
		{name: "extensions", dir: "extensions"},
		{name: "git extension tests", dir: "extensions/git/tests"},
		{name: "swiftpm sources", dir: "app/mobile/ios/Sources"},
		{name: "tanstack route folder", dir: "app/panes/src/routes/ws"},
		{name: "panes features", dir: "app/panes/src/features"},
		{name: "feature root", dir: "app/panes/src/features/chat"},
		{name: "mobile", dir: "app/mobile"},
		{name: "icons compiler", dir: "app/mobile/icons-compiler"},
		{name: "desktop", dir: "app/desktop"},
		{name: "panes library", dir: "app/panes/src/lib"},
		{name: "group inside desktop", dir: "app/desktop/other", want: flaggedVerdict},
		{name: "group inside panes library", dir: "app/panes/src/lib/other", want: flaggedVerdict},
		{name: "rfc named group without sources", dir: "api/cmd"},
		{name: "rfc named tools group", dir: "api/tools"},
		{name: "rfc named deep group", dir: "api/internal/engine/extension/internal/store"},
		{name: "unnamed group beside rfc ones", dir: "api/internal/engine/extension/internal/other", want: flaggedVerdict},
		{name: "unnamed top group", dir: "api/scripts", want: flaggedVerdict},
		{name: "other group", dir: "api/internal/other", want: flaggedVerdict},
		{name: "unlisted route group", dir: "api/internal/api/unlisted", want: flaggedVerdict},
		{name: "layer folder below a feature root", dir: "app/panes/src/features/chat/lib", want: flaggedVerdict},
		{name: "extensions look-alike", dir: "api/internal/core/extensions", want: flaggedVerdict},
		{name: "api tests look-alike", dir: "x/api/tests", want: flaggedVerdict},
		{name: "sources look-alike", dir: "api/internal/Sourcesx", want: flaggedVerdict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources := map[string][]string{tt.dir + "/leaf": named(2)}
			assertVerdict(t, verdict(folderrule.Judge(".", sources, moduleAt("")), tt.dir), tt.want)
		})
	}
}

func verdict(
	findings []finding.Finding,
	dir string,
) string {
	hit := slices.ContainsFunc(findings, func(found finding.Finding) bool {
		return found.Path == dir
	})
	if hit {
		return flaggedVerdict
	}
	return ""
}

func assertVerdict(
	t *testing.T,
	got string,
	want string,
) {
	t.Helper()
	if got != want {
		t.Errorf("verdict = %q want %q", got, want)
	}
}

func TestJudgeSingleFileExemptions(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		file string
		want string
	}{
		{name: "build script", dir: "app/mobile/crates/phone", file: "build.rs"},
		{name: "swift manifest", dir: "app/mobile/ios", file: "Package.swift"},
		{name: "xcode stub", dir: "app/mobile/icons-compiler/icons-compiler", file: "stub.swift"},
		{name: "tanstack route folder", dir: "app/panes/src/routes/ws", file: "index.tsx"},
		{name: "adapters folder", dir: "api/internal/engine/agent/adapters", file: "adapters.go"},
		{name: "adapters folder in app", dir: "app/desktop/crates/x/adapters", file: "mod.rs"},
		{name: "adapter look-alike", dir: "api/internal/engine/agent/adapter", file: "adapter.go", want: flaggedVerdict},
		{name: "adapters prefix look-alike", dir: "api/internal/engine/agent/adapters_x", file: "x.go", want: flaggedVerdict},
		{name: "other swift file", dir: "app/mobile/ios/Sources", file: "Main.swift", want: flaggedVerdict},
		{name: "other rust file", dir: "app/mobile/crates/phone", file: "lib.rs", want: flaggedVerdict},
		{name: "go package", dir: "api/internal/core/one", file: "one.go", want: flaggedVerdict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources := map[string][]string{tt.dir: {tt.file}}
			assertVerdict(t, verdict(folderrule.Judge(".", sources, moduleAt("")), tt.dir), tt.want)
		})
	}
}
