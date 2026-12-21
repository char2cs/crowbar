package declaration

type Limits struct {
	MemoryMiB int            `yaml:"memory-mib"`
	CPUMs     map[string]int `yaml:"cpu-ms"`
}
