package side

import (
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/side/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/side/source"
)

const notImage = "path is not an image"

func (r *Reader) Images(
	dir string,
	ref string,
	path string,
	oldPath string,
) (
	images source.Images,
	err error,
) {
	if !isImage(path) {
		return source.Images{}, fault.InvalidError{Reason: notImage}
	}
	texts, err := r.Read(dir, ref, path, oldPath)
	var tooLarge fault.TooLargeError
	if errors.As(err, &tooLarge) {
		return source.Images{TooLarge: true}, nil
	}
	if err != nil {
		return source.Images{}, fmt.Errorf("side: images: %w", err)
	}
	return source.Images{Old: encode(texts.Old), New: encode(texts.New)}, nil
}

func encode(content *string) *string {
	if content == nil {
		return nil
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(*content))
	return &encoded
}

func isImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp":
		return true
	}
	return false
}
