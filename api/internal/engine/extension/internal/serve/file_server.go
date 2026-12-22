package serve

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

const (
	reasonUIPath = "ui path %q must be relative, without .. segments"
	whatUIFile   = "ui file %s"
	uiPrefix     = layout.UIDir + "/"
)

type fileServer struct {
	versions version.Set
	specs    unpack.SpecReader
}

func New(
	home string,
	specs unpack.SpecReader,
) Files {
	return &fileServer{versions: version.New(home), specs: specs}
}

func (s *fileServer) Open(
	id extension.ID,
	rel string,
) (
	*os.File,
	error,
) {
	if !layout.Relative(rel) {
		return nil, fault.Invalid{Reason: fmt.Sprintf(reasonUIPath, rel)}
	}
	release, err := s.versions.Catalog.Current(id)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(filepath.Join(s.versions.Extraction.VersionDir(id, release), layout.UIDir))
	if err != nil {
		return nil, notFound(err, rel)
	}
	file, err := root.Open(rel)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, notFound(err, rel)
	}
	return regularOrClose(file, rel)
}

func (s *fileServer) UIDigest(
	id extension.ID,
) (
	digest map[string]string,
	err error,
) {
	release, err := s.versions.Catalog.Current(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(s.versions.Extraction.VersionDir(id, release), layout.ManifestName))
	if err != nil {
		return nil, err
	}
	spec, err := s.specs.Decode(data)
	if err != nil {
		return nil, err
	}
	digest = make(map[string]string)
	for name, sum := range spec.Files {
		if strings.HasPrefix(name, uiPrefix) {
			digest[name] = sum
		}
	}
	return digest, nil
}

func regularOrClose(
	file *os.File,
	rel string,
) (
	*os.File,
	error,
) {
	info, err := file.Stat()
	if err == nil && info.Mode().IsRegular() {
		return file, nil
	}
	return nil, notFound(errors.Join(err, file.Close()), rel)
}

func notFound(
	cause error,
	rel string,
) error {
	if cause != nil && !errors.Is(cause, os.ErrNotExist) {
		return cause
	}
	return fault.NotFound{What: fmt.Sprintf(whatUIFile, rel)}
}

func (s *fileServer) Author(
	id extension.ID,
) (
	author string,
	err error,
) {
	release, err := s.versions.Catalog.Current(id)
	if errors.Is(err, fault.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(s.versions.Extraction.VersionDir(id, release), layout.ManifestName))
	if err != nil {
		return "", err
	}
	var parsed manifestAuthor
	if err = yaml.Unmarshal(data, &parsed); err != nil {
		return "", fault.Invalid{Reason: err.Error()}
	}
	return parsed.Author, nil
}
