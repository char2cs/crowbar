package fixture

type declaration struct {
	Variants []string `yaml:"variants"`
	Given    []struct {
		Space    string `yaml:"space"`
		Provider string `yaml:"provider"`
	} `yaml:"given"`
}
