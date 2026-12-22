package subject

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

var ErrNoManifest = errors.New("extkit: package holds no manifest")

type Subject struct {
	Package string   `json:"-"`
	ID      string   `json:"-"`
	Version string   `json:"-"`
	Actions []string `json:"-"`
	Events  []string `json:"-"`
	Remove  string   `json:"-"`
	Retries []string `json:"-"`
	Opening []string `json:"-"`
	Repos   []string
	Seed    []session.Action
	Setup   map[string][]session.Action
	Calls   map[string]session.Action
	Pending []string
	Inputs  map[string]json.RawMessage
	Update  string
	Migrate string
}

func ApplySubjectFile(
	subj Subject,
	path string,
) (
	merged Subject,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return Subject{}, fmt.Errorf("apply subject file %s: %w", path, err)
	}
	if err = json.Unmarshal(raw, &subj); err != nil {
		return Subject{}, fmt.Errorf("apply subject file %s: %w", path, err)
	}
	return subj, nil
}

func LoadSubject(
	path string,
) (
	subj Subject,
	err error,
) {
	raw, err := readPackageManifest(path)
	if err != nil {
		return Subject{}, fmt.Errorf("load subject %s: %w", path, err)
	}
	var spec manifest.Rerun
	if err = yaml.Unmarshal(raw, &spec); err != nil {
		return Subject{}, fmt.Errorf("load subject %s: %w", path, err)
	}
	if spec.ID == "" || spec.Version == "" {
		return Subject{}, fmt.Errorf("load subject %s: %w", path, manifest.ErrIdentity)
	}
	subj = Subject{
		Package: path,
		ID:      spec.ID,
		Version: spec.Version,
		Events:  spec.Events.Subscribe,
		Remove:  spec.Contributes.Folders.Remove,
	}
	for _, action := range spec.Contributes.Actions {
		subj.Actions = append(subj.Actions, action.ID)
		if opensCoreTarget(action) {
			subj.Opening = append(subj.Opening, action.ID)
		}
		if action.Retry {
			subj.Retries = append(subj.Retries, action.ID)
		}
	}
	return subj, nil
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
	entry, err := archive.Open(manifest.ManifestName)
	if err != nil {
		return nil, errors.Join(ErrNoManifest, err)
	}
	defer func() { err = errors.Join(err, entry.Close()) }()
	return io.ReadAll(entry)
}

func opensCoreTarget(
	action manifest.RerunAction,
) (opens bool) {
	return len(action.Opens.NewThread) > 0 || action.Opens.IDETab != "" || action.Opens.Sidebar != ""
}
