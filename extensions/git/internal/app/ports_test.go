package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestPortsAreBuiltOverTheirOwnHostTables(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	imports := importsOver(host, fake.NewRepo(t))
	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"the clock reads the clock table", func(t *testing.T) {
			if got := app.PortNow(imports); !got.Equal(host.Clock.Now()) {
				t.Fatalf("now = %v, want %v", got, host.Clock.Now())
			}
		}},
		{"names come from the random table", func(t *testing.T) {
			first, second := app.PortShortNames(imports)
			if first == "" || first == second {
				t.Fatalf("names = %q, %q", first, second)
			}
		}},
		{"the log writer reaches the log table", func(t *testing.T) {
			app.PortWarn(imports, "careful")
			if entries := host.Log.Entries(); len(entries) != 1 || entries[0].Message != "careful" {
				t.Fatalf("entries = %+v", entries)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
