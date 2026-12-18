package bundle

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"gopkg.in/yaml.v3"
)

const (
	reasonUIPath = "ui path %q must be relative, without .. segments"
	whatUIFile   = "ui file %s"
	uiPrefix     = uiDir + "/"
)

type Server struct {
	versions bundleVersions
	specs    bundleSpecReader
}

func NewServer(
	home string,
	specs bundleSpecReader,
) *Server {
	return &Server{versions: bundleVersions{home: home}, specs: specs}
}

func (s *Server) Open(
	id domain.ExtensionID,
	rel string,
) (
	*os.File,
	error,
) {
	if !relativeUIPath(rel) {
		return nil, model.Invalid{Reason: fmt.Sprintf(reasonUIPath, rel)}
	}
	version, err := s.versions.Current(id)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(filepath.Join(s.versions.versionDir(id, version), uiDir))
	if err != nil {
		return nil, notFound(err, rel)
	}
	file, err := root.Open(rel)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, notFound(err, rel)
	}
	return regularOrClose(file, rel)
}

func (s *Server) UIDigest(
	id domain.ExtensionID,
) (
	digest map[string]string,
	err error,
) {
	version, err := s.versions.Current(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(s.versions.versionDir(id, version), manifestName))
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

func relativeUIPath(
	rel string,
) bool {
	return fs.ValidPath(rel) && rel != "." && !strings.Contains(rel, backslash)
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

func (s *Server) Author(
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
	data, err := os.ReadFile(filepath.Join(s.versions.versionDir(id, version), manifestName))
	if err != nil {
		return "", err
	}
	var parsed manifestAuthor
	if err = yaml.Unmarshal(data, &parsed); err != nil {
		return "", model.Invalid{Reason: err.Error()}
	}
	return parsed.Author, nil
}

type manifestAuthor struct {
	Author string `yaml:"author"`
}
