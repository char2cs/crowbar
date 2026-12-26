package allowlist_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/allowlist"
)

func assertMalformed(
	t *testing.T,
	text string,
) {
	t.Helper()
	_, err := allowlist.Parse(text)
	if !errors.Is(err, allowlist.ErrMalformed) {
		t.Errorf("err = %v want ErrMalformed", err)
	}
}

type loadCase struct {
	name    string
	path    string
	want    bool
	wantErr bool
}

func assertLoad(
	t *testing.T,
	test loadCase,
) {
	t.Helper()
	set, err := allowlist.Load(test.path)
	if (err != nil) != test.wantErr {
		t.Fatalf("err = %v wantErr %v", err, test.wantErr)
	}
	if got := set.Allows("a.go", "Branch"); got != test.want {
		t.Errorf("Allows = %v want %v", got, test.want)
	}
}

func writeFile(
	t *testing.T,
	path string,
	content string,
) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestParseRejectsMalformedLines(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{name: "one field", text: "a.go\n"},
		{name: "three fields", text: "a.go Branch extra\n"},
		{name: "second line", text: "a.go Branch\nb.go\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertMalformed(t, test.text)
		})
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.txt")
	malformed := filepath.Join(dir, "malformed.txt")
	writeFile(t, valid, "a.go Branch\n")
	writeFile(t, malformed, "a.go\n")
	tests := []loadCase{
		{name: "no path", path: ""},
		{name: "valid file", path: valid, want: true},
		{name: "malformed file", path: malformed, wantErr: true},
		{name: "missing file", path: filepath.Join(dir, "absent.txt"), wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertLoad(t, test)
		})
	}
}
