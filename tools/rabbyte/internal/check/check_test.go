package check_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/check"
)

const violations = `package utils

import "context"

// comment
type A struct{}
type B struct{}

var counter = 1

func init() {}

func Both(a int, ctx context.Context, flag bool) (int, error) {
	if a > 0 && flag || a < 0 {
		if a > 1 {
			for {
				panic("x")
			}
		}
	} else {
		return 0, nil
	}
	return 0, nil
}
`

func writeFixture(
	t *testing.T,
	name string,
	src string,
) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunGolden(t *testing.T) {
	dir := writeFixture(t, "bad.go", violations)
	findings, err := check.Run("go", []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, found := range findings {
		lines = append(lines, strings.ReplaceAll(found.String(), dir+"/", ""))
	}
	want, err := os.ReadFile(filepath.Join("testdata", "go.golden"))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(lines, "\n") + "\n"
	if got != string(want) {
		t.Errorf("golden mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunUnknownCheck(t *testing.T) {
	_, err := check.Run("rust", []string{"."})
	if !errors.Is(err, check.ErrUnknownCheck) {
		t.Errorf("err = %v, want ErrUnknownCheck", err)
	}
}

func TestRunMissingRoot(t *testing.T) {
	_, err := check.Run("go", []string{filepath.Join(t.TempDir(), "absent")})
	if err == nil {
		t.Error("expected error")
	}
}
