package folderrule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
)

func TestJudgeGroupingExemptions(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want bool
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
		{name: "swiftpm sources", dir: "app/mobile/ios/Sources"},
		{name: "tanstack route folder", dir: "app/panes/src/routes/ws"},
		{name: "panes features", dir: "app/panes/src/features"},
		{name: "feature root", dir: "app/panes/src/features/chat"},
		{name: "mobile", dir: "app/mobile"},
		{name: "icons compiler", dir: "app/mobile/icons-compiler"},
		{name: "other group", dir: "api/internal/other", want: true},
		{name: "unlisted route group", dir: "api/internal/api/stream", want: true},
		{name: "layer folder below a feature root", dir: "app/panes/src/features/chat/lib", want: true},
		{name: "sources look-alike", dir: "api/internal/Sourcesx", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources := map[string][]string{tt.dir + "/leaf": named(2)}
			assertGroupingFinding(t, folderrule.Judge(".", sources, moduleAt("")), tt.dir, tt.want)
		})
	}
}

func assertGroupingFinding(
	t *testing.T,
	findings []finding.Finding,
	dir string,
	want bool,
) {
	t.Helper()
	got := false
	for _, found := range findings {
		got = got || found.Path == dir
	}
	if got != want {
		t.Errorf("grouping finding for %s = %v want %v: %v", dir, got, want, findings)
	}
}

func TestJudgeSingleFileExemptions(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		file string
		want bool
	}{
		{name: "build script", dir: "app/mobile/ios-plugin", file: "build.rs"},
		{name: "swift manifest", dir: "app/mobile/ios", file: "Package.swift"},
		{name: "xcode stub", dir: "app/mobile/icons-compiler/icons-compiler", file: "stub.swift"},
		{name: "tanstack route folder", dir: "app/panes/src/routes/ws", file: "index.tsx"},
		{name: "other swift file", dir: "app/mobile/ios/Sources", file: "Main.swift", want: true},
		{name: "other rust file", dir: "app/mobile/ios-plugin", file: "lib.rs", want: true},
		{name: "go package", dir: "api/internal/core/one", file: "one.go", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources := map[string][]string{tt.dir: {tt.file}}
			assertGroupingFinding(t, folderrule.Judge(".", sources, moduleAt("")), tt.dir, tt.want)
		})
	}
}
