package scenario

import "errors"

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
	return validateSingle("given", f.members(), nil)
}

func (f Fixture) members() []member {
	return []member{
		{name: "space", set: f.Space != "", validate: f.validateSpace},
		{name: "repo", set: f.Repo != nil, validate: f.Repo.Validate},
		{name: "provider", set: f.Provider != "", validate: accept},
		{name: "descriptor", set: f.Descriptor != "", validate: f.validateDescriptor},
		{name: "missing-cli", set: f.MissingCLI != "", validate: f.validateMissingCLI},
		{name: "extension", set: f.Extension != "", validate: accept},
		{name: "thread", set: f.Thread != "", validate: f.validateThread},
		{name: "engine", set: f.Engine != nil, validate: f.Engine.Validate},
		{name: "hosts", set: f.Hosts != nil, validate: f.validateHosts},
	}
}

func (f Fixture) validateSpace() error {
	return validateName("space name", f.Space)
}

func (f Fixture) validateThread() error {
	return validateName("thread name", f.Thread)
}

func (f Fixture) validateDescriptor() error {
	return validateName("descriptor name", f.Descriptor)
}

func (f Fixture) validateMissingCLI() error {
	return validateName("missing cli", f.MissingCLI)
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
