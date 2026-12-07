package manifest

type Events struct {
	Subscribe   []string `yaml:"subscribe"`
	WatchIgnore []string `yaml:"watch-ignore"`
	Emit        []string `yaml:"emit"`
}
