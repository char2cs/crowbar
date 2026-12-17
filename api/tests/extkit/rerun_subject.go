package extkit

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

var (
	ErrNoManifest       = errors.New("extkit: package holds no manifest")
	ErrUnknownExclusion = errors.New("extkit: excluded action is not an action of the package")
)

type RerunSubject struct {
	Package string   `json:"-"`
	ID      string   `json:"-"`
	Version string   `json:"-"`
	Actions []string `json:"-"`
	Events  []string `json:"-"`
	Repos   []string
	Seed    []HarnessAction
	Exclude []string
	Pending []string
	Inputs  map[string]json.RawMessage
	Update  string
	Migrate string
}

func ApplySubjectFile(
	subject RerunSubject,
	path string,
) (
	merged RerunSubject,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return RerunSubject{}, fmt.Errorf("apply subject file %s: %w", path, err)
	}
	if err = json.Unmarshal(raw, &subject); err != nil {
		return RerunSubject{}, fmt.Errorf("apply subject file %s: %w", path, err)
	}
	if subject.Actions, err = without(subject.Actions, subject.Exclude); err != nil {
		return RerunSubject{}, fmt.Errorf("apply subject file %s: %w", path, err)
	}
	return subject, nil
}

func without(
	actions []string,
	excluded []string,
) (
	kept []string,
	err error,
) {
	for _, id := range excluded {
		if !slices.Contains(actions, id) {
			err = errors.Join(err, fmt.Errorf("%s: %w", id, ErrUnknownExclusion))
		}
	}
	for _, id := range actions {
		if !slices.Contains(excluded, id) {
			kept = append(kept, id)
		}
	}
	return kept, err
}

func LoadSubject(
	path string,
) (
	subject RerunSubject,
	err error,
) {
	raw, err := readPackageManifest(path)
	if err != nil {
		return RerunSubject{}, fmt.Errorf("load subject %s: %w", path, err)
	}
	var manifest rerunManifest
	if err = yaml.Unmarshal(raw, &manifest); err != nil {
		return RerunSubject{}, fmt.Errorf("load subject %s: %w", path, err)
	}
	if manifest.ID == "" || manifest.Version == "" {
		return RerunSubject{}, fmt.Errorf("load subject %s: %w", path, ErrManifestIdentity)
	}
	subject = RerunSubject{
		Package: path,
		ID:      manifest.ID,
		Version: manifest.Version,
		Events:  manifest.Events.Subscribe,
	}
	for _, action := range manifest.Contributes.Actions {
		if !action.opensCoreTarget() {
			subject.Actions = append(subject.Actions, action.ID)
		}
	}
	return subject, nil
}

func readPackageManifest(
	path string,
) (
	raw []byte,
	err error,
) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, archive.Close()) }()
	entry, err := archive.Open(manifestName)
	if err != nil {
		return nil, errors.Join(ErrNoManifest, err)
	}
	defer func() { err = errors.Join(err, entry.Close()) }()
	return io.ReadAll(entry)
}
