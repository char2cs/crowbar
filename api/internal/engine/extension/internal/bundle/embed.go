//go:build gitBundle

package bundle

import _ "embed"

//go:embed git.crowbar-ext
var embeddedGit []byte

func EmbeddedGit() []byte {
	return embeddedGit
}
