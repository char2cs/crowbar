package archive

import (
	"archive/tar"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/hometree"
)

type Writer struct {
	tw    *tar.Writer
	sums  Digests
	bytes int64
}

func (a *Writer) Sums() Digests {
	return a.sums
}

func (a *Writer) Bytes() int64 {
	return a.bytes
}

func newWriter(
	w io.Writer,
) *Writer {
	return &Writer{tw: tar.NewWriter(w), sums: Digests{}}
}

func (a *Writer) AddDir(
	rel string,
	info fs.FileInfo,
) error {
	return a.tw.WriteHeader(&tar.Header{
		Typeflag: tar.TypeDir, Name: rel + "/", Mode: durable.PrivateDirMode, ModTime: info.ModTime(),
	})
}

func (a *Writer) AddBytes(
	rel string,
	data []byte,
) error {
	if err := a.tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: rel, Mode: durable.PrivateFileMode, Size: int64(len(data))}); err != nil {
		return err
	}
	if _, err := a.tw.Write(data); err != nil {
		return err
	}
	a.sums[rel] = sha256.Sum256(data)
	return nil
}

func (a *Writer) AddFile(
	rel string,
	src string,
	info fs.FileInfo,
) (err error) {
	in, err := os.Open(filepath.Clean(src))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	header := &tar.Header{Typeflag: tar.TypeReg, Name: rel, Mode: durable.PrivateFileMode, Size: info.Size(), ModTime: info.ModTime()}
	if err := a.tw.WriteHeader(header); err != nil {
		return err
	}
	hash := sha256.New()
	if _, err := io.CopyN(io.MultiWriter(a.tw, hash), in, info.Size()); err != nil {
		return fmt.Errorf("copy %s: %w", src, err)
	}
	a.sums[rel] = [sha256.Size]byte(hash.Sum(nil))
	return nil
}

func (a *Writer) AddTree(
	dir string,
	prefix string,
	skip func(root, path string, entry fs.DirEntry) bool,
) error {
	root, found, err := hometree.ResolveRoot(dir)
	if err != nil || !found {
		return err
	}
	return filepath.WalkDir(root, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if skip(root, path, entry) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(filepath.Join(prefix, rel))
		info, err := entry.Info()
		switch {
		case err != nil:
			return err
		case entry.IsDir():
			return a.AddDir(name, info)
		case entry.Type().IsRegular():
			a.bytes += info.Size()
			return a.AddFile(name, path, info)
		default:
			return hometree.Unsupported(path, entry.Type())
		}
	})
}

func (a *Writer) Close() error {
	return a.tw.Close()
}
