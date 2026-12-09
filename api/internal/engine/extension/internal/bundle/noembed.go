//go:build !gitBundle

package bundle

func EmbeddedGit() []byte {
	return nil
}
