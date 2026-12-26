package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestNewServesTheDefaultServerForEachLanguage(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		command string
		langID  string
	}{
		{name: "go", file: "main.go", command: "gopls", langID: "go"},
		{name: "typescript", file: "app.ts", command: "typescript-language-server", langID: "typescript"},
		{name: "tsx", file: "component.tsx", command: "typescript-language-server", langID: "typescript"},
		{name: "javascript", file: "index.js", command: "typescript-language-server", langID: "typescript"},
		{name: "jsx", file: "app.jsx", command: "typescript-language-server", langID: "typescript"},
		{name: "python", file: "script.py", command: "pyright-langserver", langID: "python"},
		{name: "java", file: "Main.java", command: "jdtls", langID: "java"},
		{name: "c", file: "main.c", command: "clangd", langID: "c"},
		{name: "cpp", file: "main.cpp", command: "clangd", langID: "c"},
		{name: "cc", file: "main.cc", command: "clangd", langID: "c"},
		{name: "header", file: "types.h", command: "clangd", langID: "c"},
		{name: "hpp", file: "types.hpp", command: "clangd", langID: "c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec, ok := registry.New(nil).ForFile(tc.file)
			require.True(t, ok)
			assert.Equal(t, tc.command, spec.Command)
			assert.Equal(t, tc.langID, spec.LanguageID)
		})
	}
}

func TestNewIgnoresFilesWithoutAKnownExtension(t *testing.T) {
	for _, file := range []string{"file.unknownext", "Makefile"} {
		_, ok := registry.New(nil).ForFile(file)
		assert.False(t, ok, file)
	}
}

func TestNewAppliesOverridesOnTopOfTheDefaults(t *testing.T) {
	overrides := map[string]registry.ServerSpec{
		".go": {Command: "gopls-custom", LanguageID: "go", Extensions: []string{".go"}},
		".rb": {Command: "solargraph", Args: []string{"stdio"}, LanguageID: "ruby", Extensions: []string{".rb"}},
	}
	r := registry.New(overrides)

	goSpec, ok := r.ForFile("x.go")
	require.True(t, ok)
	assert.Equal(t, "gopls-custom", goSpec.Command)

	rubySpec, ok := r.ForFile("app.rb")
	require.True(t, ok)
	assert.Equal(t, "solargraph", rubySpec.Command)
	assert.Equal(t, "ruby", rubySpec.LanguageID)
	assert.Equal(t, []string{"stdio"}, rubySpec.Args)

	pythonSpec, ok := r.ForFile("script.py")
	require.True(t, ok)
	assert.Equal(t, "pyright-langserver", pythonSpec.Command)
}

func TestOverrideWithoutExtensionsIsKeyedByItsExtension(t *testing.T) {
	overrides := map[string]registry.ServerSpec{
		".zig": {Command: "zls", LanguageID: "zig"},
	}
	spec, ok := registry.New(overrides).ForFile("build.zig")
	require.True(t, ok)
	assert.Equal(t, "zls", spec.Command)
}

func TestForFileUsesTheExtensionOfAFullPath(t *testing.T) {
	spec, ok := registry.New(nil).ForFile("/home/user/project/main.go")
	require.True(t, ok)
	assert.Equal(t, "gopls", spec.Command)
}
