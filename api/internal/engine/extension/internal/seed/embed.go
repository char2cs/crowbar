//go:build gitBundle

package seed

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
)

const (
	stagedDir = "bundle"
	indexName = "index"
)

//go:embed bundle
var embedded embed.FS

func Embedded() (
	carried bundle.Bundle,
	err error,
) {
	staged, err := fs.Sub(embedded, stagedDir)
	if err != nil {
		return nil, fmt.Errorf("bundled: open the staged list: %w", err)
	}
	index, err := fs.ReadFile(staged, indexName)
	if err != nil {
		return nil, fmt.Errorf("bundled: read %s: %w", indexName, err)
	}
	return Read(string(index), staged)
}
