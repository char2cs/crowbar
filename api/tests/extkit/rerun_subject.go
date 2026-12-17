package extkit

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var ErrNoManifest = errors.New("extkit: package holds no manifest")

type RerunSubject struct {
	Package string   `json:"-"`
	ID      string   `json:"-"`
	Version string   `json:"-"`
	Actions []string `json:"-"`
	Events  []string `json:"-"`
	Remove  string   `json:"-"`
	Retries []string `json:"-"`
	Opening []string `json:"-"`
	Repos   []string
	Seed    []HarnessAction
	Setup   map[string][]HarnessAction
	Calls   map[string]HarnessAction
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
	return subject, nil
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
		Remove:  manifest.Contributes.Folders.Remove,
	}
	for _, action := range manifest.Contributes.Actions {
		subject.Actions = append(subject.Actions, action.ID)
		if opensCoreTarget(action) {
			subject.Opening = append(subject.Opening, action.ID)
		}
		if action.Retry {
			subject.Retries = append(subject.Retries, action.ID)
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

func opensCoreTarget(
	action rerunManifestAction,
) (opens bool) {
	return len(action.Opens.NewThread) > 0 || action.Opens.IDETab != "" || action.Opens.Sidebar != ""
}
