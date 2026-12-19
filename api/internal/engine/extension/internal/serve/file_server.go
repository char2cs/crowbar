package serve

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
	"gopkg.in/yaml.v3"
)

const (
	reasonUIPath = "ui path %q must be relative, without .. segments"
	whatUIFile   = "ui file %s"
	uiPrefix     = layout.UIDir + "/"
)

type fileServer struct {
	versions *version.Versions
	specs    unpack.SpecReader
}

func New(
	home string,
	specs unpack.SpecReader,
) Server {
	return &fileServer{versions: version.New(home), specs: specs}
}

func (s *fileServer) Open(
	id domain.ExtensionID,
	rel string,
) (
	*os.File,
	error,
) {
	if !layout.Relative(rel) {
		return nil, model.Invalid{Reason: fmt.Sprintf(reasonUIPath, rel)}
	}
	version, err := s.versions.Current(id)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(filepath.Join(s.versions.VersionDir(id, version), layout.UIDir))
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
	id domain.ExtensionID,
) (
	digest map[string]string,
	err error,
) {
	version, err := s.versions.Current(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(s.versions.VersionDir(id, version), layout.ManifestName))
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
	return model.NotFound{What: fmt.Sprintf(whatUIFile, rel)}
}

func (s *fileServer) Author(
	id domain.ExtensionID,
) (
	author string,
	err error,
) {
	version, err := s.versions.Current(id)
	if errors.Is(err, model.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(s.versions.VersionDir(id, version), layout.ManifestName))
	if err != nil {
		return "", err
	}
	var parsed manifestAuthor
	if err = yaml.Unmarshal(data, &parsed); err != nil {
		return "", model.Invalid{Reason: err.Error()}
	}
	return parsed.Author, nil
}
