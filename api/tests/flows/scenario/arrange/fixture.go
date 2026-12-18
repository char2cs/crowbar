package arrange

import (
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrNoHosts = errors.New("scenario: hosts needs at least one entry")

type Fixture struct {
	Space      string         `yaml:"space"`
	Repo       *RepoFixture   `yaml:"repo"`
	Provider   string         `yaml:"provider"`
	Descriptor string         `yaml:"descriptor"`
	MissingCLI string         `yaml:"missing-cli"`
	Extension  string         `yaml:"extension"`
	Thread     string         `yaml:"thread"`
	Engine     *EngineFixture `yaml:"engine"`
	Hosts      []HostFixture  `yaml:"hosts"`
}

func (f Fixture) Validate() error {
	return kind.ValidateSingle("given", f.members(), nil)
}

func (f Fixture) members() []kind.Member {
	return []kind.Member{
		{Name: "space", Set: f.Space != "", Validate: f.validateSpace},
		{Name: "repo", Set: f.Repo != nil, Validate: f.Repo.Validate},
		{Name: "provider", Set: f.Provider != "", Validate: kind.Accept},
		{Name: "descriptor", Set: f.Descriptor != "", Validate: f.validateDescriptor},
		{Name: "missing-cli", Set: f.MissingCLI != "", Validate: f.validateMissingCLI},
		{Name: "extension", Set: f.Extension != "", Validate: kind.Accept},
		{Name: "thread", Set: f.Thread != "", Validate: f.validateThread},
		{Name: "engine", Set: f.Engine != nil, Validate: f.Engine.Validate},
		{Name: "hosts", Set: f.Hosts != nil, Validate: f.validateHosts},
	}
}

func (f Fixture) validateSpace() error {
	return kind.ValidateName("space name", f.Space)
}

func (f Fixture) validateThread() error {
	return kind.ValidateName("thread name", f.Thread)
}

func (f Fixture) validateDescriptor() error {
	return kind.ValidateName("descriptor name", f.Descriptor)
}

func (f Fixture) validateMissingCLI() error {
	return kind.ValidateName("missing cli", f.MissingCLI)
}

func (f Fixture) validateHosts() error {
	if len(f.Hosts) == 0 {
		return ErrNoHosts
	}
	for _, host := range f.Hosts {
		if err := host.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (f Fixture) ReferenceNames() (names []string) {
	if f.Space != "" {
		names = append(names, SpacePath(f.Space), SpaceID(f.Space))
	}
	if f.Thread != "" {
		names = append(names, ThreadID(f.Thread))
	}
	if f.Repo != nil && f.Repo.Name != "" {
		names = append(names, RepoPath(f.Repo.Name))
	}
	for _, host := range f.Hosts {
		names = append(names, HostURL(host.Name), HostCode(host.Name))
	}
	return names
}
