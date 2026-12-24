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

const (
	imageChunkBytes = 180 * 1024
	oldSide         = "old"
	newSide         = "new"
	notImage        = "path is not an image"
	unknownSide     = "side must be old or new"
	outsideImage    = "offset is outside the image"
)

func (r *Reader) Images(
	dir string,
	ref string,
	path string,
	oldPath string,
	which string,
	offset int,
) (
	chunk source.ImageChunk,
	err error,
) {
	if !isImage(path) {
		return source.ImageChunk{}, fault.InvalidError{Reason: notImage}
	}
	content, err := r.imageSide(dir, ref, path, oldPath, which)
	var tooLarge fault.TooLargeError
	if errors.As(err, &tooLarge) {
		return source.ImageChunk{TooLarge: true}, nil
	}
	if err != nil {
		return source.ImageChunk{}, fmt.Errorf("side: images: %w", err)
	}
	if content == nil {
		return source.ImageChunk{}, nil
	}
	return chunkAt(*content, offset)
}

func (r *Reader) imageSide(
	dir string,
	ref string,
	path string,
	oldPath string,
	which string,
) (
	content *string,
	err error,
) {
	if oldPath == "" {
		oldPath = path
	}
	if err = check(ref, path, oldPath); err != nil {
		return nil, err
	}
	switch which {
	case oldSide:
		base, _, _ := strings.Cut(ref, rangeMarker)
		return r.revision(dir, base, oldPath)
	case newSide:
		return r.newSide(dir, ref, path)
	}
	return nil, fault.InvalidError{Reason: unknownSide}
}

func chunkAt(
	content string,
	offset int,
) (
	chunk source.ImageChunk,
	err error,
) {
	if offset < 0 || offset > len(content) {
		return source.ImageChunk{}, fault.InvalidError{Reason: outsideImage}
	}
	end := min(offset+imageChunkBytes, len(content))
	data := base64.StdEncoding.EncodeToString([]byte(content[offset:end]))
	chunk.Data = &data
	if end < len(content) {
		chunk.Next = end
	}
	return chunk, nil
}

func isImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp":
		return true
	}
	return false
}
