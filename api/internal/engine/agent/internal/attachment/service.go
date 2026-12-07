package attachment

import (
	"fmt"
	"hash/maphash"
	"os"
	"path"
	"sync"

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

type Service struct {
	dir   func(threadID string) string
	locks [lockStripes]sync.Mutex
	seed  maphash.Seed
}

func New(
	attachmentsDir func(threadID string) string,
) *Service {
	return &Service{dir: attachmentsDir, seed: maphash.MakeSeed()}
}

func (s *Service) lock(
	key string,
) (
	unlock func(),
) {
	mu := &s.locks[maphash.String(s.seed, key)%lockStripes]
	mu.Lock()
	return mu.Unlock
}

func (s *Service) createRoot(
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

func (s *Service) openRoot(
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

func (s *Service) lockUpload(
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
