package attachment

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	stagingDir = ".uploads"
	stagingExt = ".part"
	stagingTTL = 24 * time.Hour
	nameJoin   = "-"
	cwdName    = "."
	parentName = ".."
)

func sanitizeName(
	name string,
) string {
	base := filepath.Base(filepath.Clean(name))
	isUnusable := base == "" || base == cwdName || base == parentName || base == string(filepath.Separator)
	if isUnusable {
		return ""
	}
	return collapseUnsafe(base)
}

func collapseUnsafe(
	name string,
) string {
	var out strings.Builder
	inRun := false
	for _, c := range name {
		isUnsafe := unicode.IsSpace(c) || strings.ContainsRune("()[]", c)
		if isUnsafe && inRun {
			continue
		}
		inRun = isUnsafe
		if isUnsafe {
			c = '_'
		}
		out.WriteRune(c)
	}
	return out.String()
}

func partName(
	uploadID string,
) (
	string,
	error,
) {
	if !validID(uploadID) {
		return "", fmt.Errorf("attachment: invalid id: %w", problem.ErrInvalidArgument)
	}
	return path.Join(stagingDir, uploadID+stagingExt), nil
}

func storedName(
	uploadID string,
	originalName string,
) (
	string,
	error,
) {
	base := sanitizeName(originalName)
	if base == "" {
		return "", fmt.Errorf("attachment: original name required: %w", problem.ErrInvalidArgument)
	}
	return uploadID + nameJoin + base, nil
}

func closeRoot(
	root *os.Root,
	err *error,
) {
	*err = errors.Join(*err, root.Close())
}

func (s *Service) Begin(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	received int64,
	err error,
) {
	part, err := partName(uploadID)
	if err != nil {
		return 0, err
	}
	fileName, err := storedName(uploadID, originalName)
	if err != nil {
		return 0, err
	}
	if size < 0 || size > MaxBytes {
		return 0, fmt.Errorf("attachment: %w", ErrTooLarge)
	}
	root, err := s.createRoot(threadID)
	if err != nil {
		return 0, err
	}
	defer closeRoot(root, &err)
	defer s.lockUpload(threadID, uploadID)()
	held, _, found, err := storedUpload(root, fileName, size)
	if err != nil || found {
		return held, err
	}
	if err := root.MkdirAll(stagingDir, privateDirMode); err != nil {
		return 0, fmt.Errorf("attachment: create staging directory: %w", err)
	}
	sweepStaging(root)
	f, err := root.OpenFile(part, os.O_RDWR|os.O_CREATE, privateFile)
	if err != nil {
		return 0, fmt.Errorf("attachment: open staging file: %w", err)
	}
	_, held, err = readHead(f)
	return held, errors.Join(err, f.Close())
}

func sweepStaging(
	root *os.Root,
) {
	dir, err := root.Open(stagingDir)
	if err != nil {
		return
	}
	entries, err := dir.ReadDir(-1)
	if err := errors.Join(err, dir.Close()); err != nil {
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || time.Since(info.ModTime()) <= stagingTTL {
			continue
		}
		if err := root.Remove(path.Join(stagingDir, e.Name())); err != nil {
			slog.Warn("attachment: sweep stale upload", "file", e.Name(), "err", err)
		}
	}
}

func (s *Service) Append(
	threadID string,
	uploadID string,
	offset int64,
	chunk io.Reader,
) (
	received int64,
	err error,
) {
	part, err := partName(uploadID)
	if err != nil {
		return 0, err
	}
	data, err := io.ReadAll(io.LimitReader(chunk, MaxBytes+1))
	if err != nil {
		return 0, fmt.Errorf("attachment: read chunk: %w", err)
	}
	end := offset + int64(len(data))
	if offset < 0 || end > MaxBytes {
		return 0, fmt.Errorf("attachment: %w", ErrTooLarge)
	}
	root, err := s.openRoot(threadID)
	if err != nil {
		return 0, err
	}
	defer closeRoot(root, &err)
	defer s.lockUpload(threadID, uploadID)()
	f, err := root.OpenFile(part, os.O_RDWR, privateFile)
	if err != nil {
		return 0, ErrNotFound
	}
	return writeChunk(f, offset, data)
}

func writeChunk(
	f *os.File,
	offset int64,
	data []byte,
) (
	received int64,
	err error,
) {
	_, have, err := readHead(f)
	if err != nil {
		return 0, errors.Join(err, f.Close())
	}
	end := offset + int64(len(data))
	isGapOrOverlap := offset > have || (offset < have && end > have)
	if isGapOrOverlap {
		return 0, errors.Join(fmt.Errorf("attachment: chunk at %d, holding %d: %w", offset, have, problem.ErrConflict), f.Close())
	}
	if end <= have {
		return have, f.Close()
	}
	if _, err := f.WriteAt(data, offset); err != nil {
		return 0, errors.Join(fmt.Errorf("attachment: write chunk: %w", err), f.Truncate(have), f.Close())
	}
	return end, f.Close()
}

func (s *Service) Complete(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	stored StoredAttachment,
	err error,
) {
	part, err := partName(uploadID)
	if err != nil {
		return StoredAttachment{}, err
	}
	fileName, err := storedName(uploadID, originalName)
	if err != nil {
		return StoredAttachment{}, err
	}
	root, err := s.openRoot(threadID)
	if err != nil {
		return StoredAttachment{}, err
	}
	defer closeRoot(root, &err)
	defer s.lockUpload(threadID, uploadID)()
	detected, err := publish(root, part, fileName, size)
	if err != nil {
		return StoredAttachment{}, err
	}
	return StoredAttachment{
		Ref:         ref(threadID, fileName),
		FileName:    fileName,
		Size:        int(size),
		ContentType: detected,
	}, nil
}

func publish(
	root *os.Root,
	part string,
	fileName string,
	size int64,
) (
	detected string,
	err error,
) {
	f, err := root.OpenFile(part, os.O_RDWR, privateFile)
	if err != nil {
		return alreadyPublished(root, fileName, size)
	}
	head, have, err := readHead(f)
	isComplete := size > 0 && have == size
	if err == nil && isComplete {
		err = f.Sync()
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	if have != size {
		return "", fmt.Errorf("attachment: holding %d of %d bytes: %w", have, size, problem.ErrConflict)
	}
	if err := link(root, part, fileName); err != nil {
		return "", err
	}
	if err := root.Remove(part); err != nil {
		return "", fmt.Errorf("attachment: remove staging file: %w", err)
	}
	return contentType(head), nil
}

func link(
	root *os.Root,
	part string,
	fileName string,
) error {
	err := root.Link(part, fileName)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("attachment: %q already exists: %w", fileName, problem.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("attachment: publish upload: %w", err)
	}
	return nil
}

func alreadyPublished(
	root *os.Root,
	fileName string,
	size int64,
) (
	detected string,
	err error,
) {
	_, detected, found, err := storedUpload(root, fileName, size)
	if err == nil && !found {
		err = ErrNotFound
	}
	return detected, err
}

func readHead(
	f *os.File,
) (
	head []byte,
	have int64,
	err error,
) {
	info, err := f.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("attachment: stat file: %w", err)
	}
	buf := make([]byte, sniffBytes)
	n, err := io.ReadFull(f, buf)
	isShort := errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF)
	if err != nil && !isShort {
		return nil, 0, fmt.Errorf("attachment: read file: %w", err)
	}
	return buf[:n], info.Size(), nil
}

func (s *Service) Abort(
	threadID string,
	uploadID string,
) (
	err error,
) {
	part, err := partName(uploadID)
	if err != nil {
		return err
	}
	root, err := s.openRoot(threadID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	defer closeRoot(root, &err)
	defer s.lockUpload(threadID, uploadID)()
	if err := root.Remove(part); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("attachment: abort upload: %w", err)
	}
	return nil
}

func storedUpload(
	root *os.Root,
	fileName string,
	size int64,
) (
	held int64,
	detected string,
	found bool,
	err error,
) {
	f, err := root.Open(fileName)
	if errors.Is(err, os.ErrNotExist) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, fmt.Errorf("attachment: open stored attachment: %w", err)
	}
	head, have, err := readHead(f)
	if err := errors.Join(err, f.Close()); err != nil {
		return 0, "", false, err
	}
	if have != size {
		return 0, "", false, fmt.Errorf("attachment: %q already exists: %w", fileName, problem.ErrConflict)
	}
	return have, contentType(head), true, nil
}
