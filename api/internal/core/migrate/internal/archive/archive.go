package archive

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
)

const Ext = ".tar.gz"

func Write(
	path string,
	fill func(*Writer) error,
) (
	*Writer,
	error,
) {
	out, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, durable.PrivateFileMode)
	if err != nil {
		return nil, err
	}
	zw := gzip.NewWriter(out)
	a := newWriter(zw)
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
