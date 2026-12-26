//go:build !gitBundle

package seed

func EmbeddedGit() []byte {
	return nil
}
