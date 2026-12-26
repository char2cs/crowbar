package attachment

import (
	"bytes"
	"errors"
	"fmt"
	"hash/maphash"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	MaxBytes       = 25 << 20
	lockStripes    = 64
	privateDirMode = 0o700
	privateFile    = 0o600
	refPrefix      = "threads/"
	refMiddle      = "/attachments/"
	maxIDLength    = 128
)

type storage struct {
	dir   func(threadID string) string
	locks [lockStripes]sync.Mutex
	seed  maphash.Seed
}

func (s *storage) lock(
	key string,
) (
	unlock func(),
) {
	mu := &s.locks[maphash.String(s.seed, key)%lockStripes]
	mu.Lock()
	return mu.Unlock
}

func (s *storage) createRoot(
	threadID string,
) (
	root *os.Root,
	err error,
) {
	if !validID(threadID) {
		return nil, fmt.Errorf("attachment: invalid thread id: %w", problem.ErrInvalidArgument)
	}
	dir := s.dir(threadID)
	if err := os.MkdirAll(dir, privateDirMode); err != nil {
		return nil, fmt.Errorf("attachment: create directory: %w", err)
	}
	root, err = os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("attachment: open directory: %w", err)
	}
	return root, nil
}

func (s *storage) openRoot(
	threadID string,
) (
	root *os.Root,
	err error,
) {
	if !validID(threadID) {
		return nil, ErrNotFound
	}
	root, err = os.OpenRoot(s.dir(threadID))
	if err != nil {
		return nil, ErrNotFound
	}
	return root, nil
}

func (s *storage) lockUpload(
	threadID string,
	uploadID string,
) (
	unlock func(),
) {
	return s.lock(path.Join(threadID, uploadID))
}

func ref(
	threadID string,
	fileName string,
) string {
	return refPrefix + threadID + refMiddle + fileName
}

func validID(
	id string,
) bool {
	if id == "" || len(id) > maxIDLength {
		return false
	}
	for _, c := range id {
		isAllowed := c == '_' || c == '-' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if !isAllowed {
			return false
		}
	}
	return true
}

func (s *storage) Upload(
	threadID string,
	uploadID string,
	originalName string,
	data []byte,
) (
	StoredAttachment,
	error,
) {
	if len(data) > MaxBytes {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", ErrTooLarge)
	}
	size := int64(len(data))
	if originalName == "" {
		originalName = SyntheticName(contentType(data), func() string {
			return time.Now().UTC().Format(syntheticTimeLayout)
		})
	}
	if _, err := s.Begin(threadID, uploadID, originalName, size); err != nil {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", err)
	}
	_, err := s.Append(threadID, uploadID, 0, bytes.NewReader(data))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", err)
	}
	stored, err := s.Complete(threadID, uploadID, originalName, size)
	if err != nil {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", err)
	}
	return stored, nil
}

func (s *storage) Get(
	threadID string,
	fileName string,
) (
	data []byte,
	detected string,
	err error,
) {
	if fileName == "" || fileName != filepath.Base(fileName) {
		return nil, "", ErrNotFound
	}
	root, err := s.openRoot(threadID)
	if err != nil {
		return nil, "", err
	}
	defer closeRoot(root, &err)
	info, err := root.Stat(fileName)
	if err != nil || info.Size() > MaxBytes {
		return nil, "", ErrNotFound
	}
	f, err := root.Open(fileName)
	if err != nil {
		return nil, "", ErrNotFound
	}
	data, err = io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if closeErr := f.Close(); closeErr != nil {
		return nil, "", fmt.Errorf("attachment: close %s: %w", fileName, closeErr)
	}
	if err != nil || int64(len(data)) > MaxBytes {
		return nil, "", ErrNotFound
	}
	return data, contentType(data), nil
}

const (
	imagePrefix = "image/"
	svgContent  = "image/svg+xml"
	svgMarker   = "<svg"
	sniffBytes  = 512
)

func contentType(
	data []byte,
) string {
	detected := http.DetectContentType(data)
	if strings.HasPrefix(detected, imagePrefix) {
		return detected
	}
	head := data[:min(len(data), sniffBytes)]
	if bytes.Contains(head, []byte(svgMarker)) {
		return svgContent
	}
	return detected
}

const (
	syntheticPrefix   = "pasted-image-"
	fallbackExtension = ".bin"
	pngContent        = "image/png"
	jpegContent       = "image/jpeg"
	gifContent        = "image/gif"
	webpContent       = "image/webp"
	pdfContent        = "application/pdf"

	syntheticTimeLayout = "20060102T150405"
)

func SyntheticName(
	contentType string,
	now func() string,
) string {
	return syntheticPrefix + now() + extensionFor(contentType)
}

func extensionFor(
	contentType string,
) string {
	switch contentType {
	case pngContent:
		return ".png"
	case jpegContent:
		return ".jpg"
	case gifContent:
		return ".gif"
	case webpContent:
		return ".webp"
	case pdfContent:
		return ".pdf"
	default:
		return fallbackExtension
	}
}
