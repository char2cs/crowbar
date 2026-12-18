package lexer_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
)

func assertSupported(
	t *testing.T,
	path string,
) {
	t.Helper()
	scan, ok := lexer.For(path)
	if !ok || scan == nil {
		t.Errorf("For(%q) should find a scanner", path)
	}
}

func assertUnsupported(
	t *testing.T,
	path string,
) {
	t.Helper()
	scan, ok := lexer.For(path)
	if ok || scan != nil {
		t.Errorf("For(%q) should find no scanner", path)
	}
}

func TestForSupported(t *testing.T) {
	paths := []string{
		"a/b.rs", "a/b.ts", "a/b.tsx", "a/b.mjs", "a/b.css", "a/b.wit", "a/b.yml", "a/b.yaml",
		"a/b.toml", "a/b.sh", "a/b.jsx", "a/b.py", "a/b.awk", "a/b.swift", "a/b.html", "a/b.htm", "a/b.sql", "a/Makefile", "a/rules.mk", "a/Dockerfile", "a/Dockerfile.dev", "a/app.Dockerfile",
		"a/b.astro", "a/b.c", "a/b.h", "a/b.m", "a/b.mm", "a/go.mod", "a/vite-env.d.ts",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			assertSupported(t, path)
		})
	}
}

func TestForUnsupported(t *testing.T) {
	for _, path := range []string{"a/b.go", "a/b.json", "a/README.md"} {
		t.Run(path, func(t *testing.T) {
			assertUnsupported(t, path)
		})
	}
}
