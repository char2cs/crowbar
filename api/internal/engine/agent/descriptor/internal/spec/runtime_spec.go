package spec

type RuntimeSpec struct {
	Transport string    `yaml:"transport"`
	API       APISpec   `yaml:"api"`
	Hooks     HooksWire `yaml:"hooks"`
	Spawn     SpawnSpec `yaml:"spawn"`
	Hotswap   bool      `yaml:"hotswap"`
}
