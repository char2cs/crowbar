package bundled

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage/bigtree"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
)

const (
	FileDirMode     = 0o700
	spacesDirName   = "spaces"
	reposDirName    = "repos"
	providersDir    = "providers"
	descriptorsDir  = "descriptors"
	scriptExtension = ".yaml"
	packageSuffix   = ".crowbar-ext"
	linkName        = "linked"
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

func Place(
	ctx context.Context,
	fixtures string,
	workdir string,
	declared []arrange.Fixture,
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
	fixture arrange.Fixture,
) error {
	switch {
	case fixture.Space != "":
		return p.copySpace(fixtures, fixture.Space)
	case fixture.Repo != nil:
		return p.buildRepo(ctx, *fixture.Repo)
	case fixture.Provider != "":
		p.Provider = ProviderScript(fixtures, fixture.Provider)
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
	if err := stage.CopyFixture(filepath.Join(fixtures, spacesDirName, name), path); err != nil {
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
	spec arrange.RepoFixture,
) error {
	parent := filepath.Join(p.Workdir, reposDirName)
	if spec.Name != "" {
		parent = filepath.Join(parent, spec.Name)
	}
	repo, err := stage.BuildRepo(ctx, parent, stage.RepoSpec{
		Commits: spec.Commits,
		Origin:  spec.Origin,
		Tree:    bigtree.Shape{Folders: spec.Folders, Files: spec.Files},
		Changed: spec.Changed,
	})
	if err != nil {
		return fmt.Errorf("place repo: %w", err)
	}
	given, err := givenPath(repo.Path, filepath.Join(parent, linkName), spec.Linked)
	if err != nil {
		return fmt.Errorf("place repo: %w", err)
	}
	if spec.Name != "" {
		p.Repos[spec.Name] = given
	}
	if p.Repo == "" {
		p.Repo = given
	}
	return nil
}

func givenPath(
	real string,
	link string,
	linked bool,
) (
	path string,
	err error,
) {
	if !linked {
		return real, nil
	}
	if err = os.Symlink(real, link); err != nil {
		return "", fmt.Errorf("link %s: %w", link, err)
	}
	return link, nil
}

func ProviderScript(
	fixtures string,
	name string,
) string {
	return filepath.Join(fixtures, providersDir, name+scriptExtension)
}

func ExtensionPackage(
	packages string,
	extension string,
) string {
	return filepath.Join(packages, packageFile(extension)+packageSuffix)
}
