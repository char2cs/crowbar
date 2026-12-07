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
	extensionsDir   = "extensions"
	scriptExtension = ".yaml"
	packageSuffix   = ".crowbar-ext"
)

type Placement struct {
	Workdir  string
	Space    string
	Repo     string
	Provider string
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
		p.Space = filepath.Join(p.Workdir, spacesDirName, fixture.Space)
		return engine.CopyFixture(filepath.Join(fixtures, spacesDirName, fixture.Space), p.Space)
	case fixture.Repo != nil:
		return p.buildRepo(ctx, *fixture.Repo)
	case fixture.Provider != "":
		p.Provider = providerScript(fixtures, fixture.Provider)
	}
	return nil
}

func (p *Placement) buildRepo(
	ctx context.Context,
	spec scenario.RepoFixture,
) error {
	repo, err := engine.BuildRepo(ctx, filepath.Join(p.Workdir, reposDirName), engine.RepoSpec{
		Commits: spec.Commits,
		Origin:  spec.Origin,
	})
	if err != nil {
		return fmt.Errorf("place repo: %w", err)
	}
	p.Repo = repo.Path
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
