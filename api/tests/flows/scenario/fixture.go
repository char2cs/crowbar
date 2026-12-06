package scenario

type Fixture struct {
	Space     string       `yaml:"space"`
	Repo      *RepoFixture `yaml:"repo"`
	Provider  string       `yaml:"provider"`
	Extension string       `yaml:"extension"`
}

func (f Fixture) Validate() error {
	return validateSingle("given", f.members(), nil)
}

func (f Fixture) members() []member {
	return []member{
		{name: "space", set: f.Space != "", validate: accept},
		{name: "repo", set: f.Repo != nil, validate: f.Repo.Validate},
		{name: "provider", set: f.Provider != "", validate: accept},
		{name: "extension", set: f.Extension != "", validate: accept},
	}
}
