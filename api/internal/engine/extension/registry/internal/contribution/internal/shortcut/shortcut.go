package shortcut

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"

func From(
	declared manifest.Shortcut,
) Declaration {
	return Declaration{When: declared.When, Show: declared.Show}
}
