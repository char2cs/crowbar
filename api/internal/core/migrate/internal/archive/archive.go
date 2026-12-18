package archive

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/tree"
)

const Ext = ".tar.gz"

func newArchiver(
	w io.Writer,
) *Archiver {
	return &Archiver{tw: tar.NewWriter(w), sums: Digests{}}
}

func (a *Archiver) AddDir(
	rel string,
	info fs.FileInfo,
) error {
	return a.tw.WriteHeader(&tar.Header{
		Typeflag: tar.TypeDir, Name: rel + "/", Mode: durable.PrivateDirMode, ModTime: info.ModTime(),
	})
}

func (a *Archiver) AddBytes(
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

func (a *Archiver) AddFile(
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

func (a *Archiver) AddTree(
	dir string,
	prefix string,
	skip func(root, path string, entry fs.DirEntry) bool,
) error {
	root, found, err := tree.ResolveRoot(dir)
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
			return tree.Unsupported(path, entry.Type())
		}
	})
}

func (a *Archiver) Close() error {
	return a.tw.Close()
}

func Write(
	path string,
	fill func(*Archiver) error,
) (
	*Archiver,
	error,
) {
	out, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, durable.PrivateFileMode)
	if err != nil {
		return nil, err
	}
	zw := gzip.NewWriter(out)
	a := newArchiver(zw)
	err = fill(a)
	if err == nil {
		err = a.Close()
	}
	if err == nil {
		err = zw.Close()
	}
	if err == nil {
		err = out.Sync()
	}
	return a, errors.Join(err, out.Close())
}

func ReadDigests(
	path string,
) (
	_ Digests,
	err error,
) {
	in, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	zr, err := gzip.NewReader(in)
	if err != nil {
		return nil, fmt.Errorf("migrate: backup: read %s: %w", path, err)
	}
	out := Digests{}
	tr := tar.NewReader(zr)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("migrate: backup: read %s: %w", path, err)
		}
		if !filepath.IsLocal(filepath.FromSlash(strings.TrimSuffix(header.Name, "/"))) {
			return nil, fmt.Errorf("migrate: backup: %s holds %q, which is not under the home", path, header.Name)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		hash := sha256.New()
		if _, err := io.CopyN(hash, tr, header.Size); err != nil {
			return nil, fmt.Errorf("migrate: backup: read %s: %w", path, err)
		}
		out[header.Name] = [sha256.Size]byte(hash.Sum(nil))
	}
}

func Verify(
	path string,
	want Digests,
) error {
	got, err := ReadDigests(path)
	if err != nil {
		return err
	}
	if !maps.Equal(got, want) {
		return fmt.Errorf("migrate: backup: %s does not read back as written", path)
	}
	return nil
}
