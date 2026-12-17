package variant

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	fileDirMode     = 0o700
	spacesDirName   = "spaces"
	reposDirName    = "repos"
	providersDir    = "providers"
	descriptorsDir  = "descriptors"
	extensionsDir   = "extensions"
	scriptExtension = ".yaml"
	packageSuffix   = ".crowbar-ext"
)

type Placement struct {
	Workdir      string
	Space        string
	Spaces       map[string]string
	Repo         string
	Repos        map[string]string
	Provider     string
	Descriptors  []string
	Missing      []string
	Path         string
	ClaudeConfig string
	Host         string
	DeviceURL    string
}

func place(
	ctx context.Context,
	fixtures string,
	workdir string,
	declared []scenario.Fixture,
) (
	placement Placement,
	err error,
) {
	placement.Workdir = workdir
	placement.Spaces = map[string]string{}
	placement.Repos = map[string]string{}
	for _, fixture := range declared {
		if err = placement.apply(ctx, fixtures, fixture); err != nil {
			return Placement{}, err
		}
	}
	return placement, nil
}

func (p Placement) Root() string {
	if p.Space != "" {
		return p.Space
	}
	if p.Repo != "" {
		return p.Repo
	}
	return p.Workdir
}

func (p *Placement) apply(
	ctx context.Context,
	fixtures string,
	fixture scenario.Fixture,
) error {
	switch {
	case fixture.Space != "":
		return p.copySpace(fixtures, fixture.Space)
	case fixture.Repo != nil:
		return p.buildRepo(ctx, *fixture.Repo)
	case fixture.Provider != "":
		p.Provider = providerScript(fixtures, fixture.Provider)
	case fixture.Descriptor != "":
		p.Descriptors = append(p.Descriptors, filepath.Join(fixtures, descriptorsDir, fixture.Descriptor+scriptExtension))
	case fixture.MissingCLI != "":
		p.Missing = append(p.Missing, fixture.MissingCLI)
	}
	return nil
}

func (p *Placement) copySpace(
	fixtures string,
	name string,
) error {
	path := filepath.Join(p.Workdir, spacesDirName, name)
	if err := engine.CopyFixture(filepath.Join(fixtures, spacesDirName, name), path); err != nil {
		return fmt.Errorf("place space %q: %w", name, err)
	}
	p.Spaces[name] = path
	if p.Space == "" {
		p.Space = path
	}
	return nil
}

func (p *Placement) buildRepo(
	ctx context.Context,
	spec scenario.RepoFixture,
) error {
	parent := filepath.Join(p.Workdir, reposDirName)
	if spec.Name != "" {
		parent = filepath.Join(parent, spec.Name)
	}
	repo, err := engine.BuildRepo(ctx, parent, engine.RepoSpec{
		Commits: spec.Commits,
		Origin:  spec.Origin,
	})
	if err != nil {
		return fmt.Errorf("place repo: %w", err)
	}
	if spec.Name != "" {
		p.Repos[spec.Name] = repo.Path
	}
	if p.Repo == "" {
		p.Repo = repo.Path
	}
	return nil
}

func providerScript(
	fixtures string,
	name string,
) string {
	return filepath.Join(fixtures, providersDir, name+scriptExtension)
}

func extensionPackage(
	fixtures string,
	extension string,
) string {
	return filepath.Join(fixtures, extensionsDir, extension+packageSuffix)
}
