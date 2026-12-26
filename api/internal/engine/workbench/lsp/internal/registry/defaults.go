package registry

func defaultIndex() (index fileIndex) {
	index = make(fileIndex)
	for _, spec := range defaultSpecs() {
		for _, ext := range spec.Extensions {
			index[ext] = spec
		}
	}
	return index
}

func defaultSpecs() []ServerSpec {
	return []ServerSpec{
		{
			Command:               "gopls",
			LanguageID:            "go",
			Extensions:            []string{".go"},
			InitializationOptions: map[string]any{"semanticTokens": true},
		},
		{
			Command:    "typescript-language-server",
			Args:       []string{"--stdio"},
			LanguageID: "typescript",
			Extensions: []string{".ts", ".tsx", ".js", ".jsx"},
		},
		{
			Command:    "pyright-langserver",
			Args:       []string{"--stdio"},
			LanguageID: "python",
			Extensions: []string{".py"},
		},
		{
			Command:    "jdtls",
			LanguageID: "java",
			Extensions: []string{".java"},
		},
		{
			Command:    "clangd",
			LanguageID: "c",
			Extensions: []string{".c", ".cpp", ".cc", ".h", ".hpp"},
		},
	}
}
