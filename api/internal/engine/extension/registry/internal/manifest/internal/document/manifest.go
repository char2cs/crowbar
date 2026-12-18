package document

type Manifest struct {
	Manifest       int               `yaml:"manifest"`
	ID             string            `yaml:"id"`
	Name           string            `yaml:"name"`
	Version        string            `yaml:"version"`
	Author         string            `yaml:"author"`
	Description    string            `yaml:"description"`
	World          string            `yaml:"world"`
	Wasm           string            `yaml:"wasm"`
	UI             string            `yaml:"ui"`
	Files          map[string]string `yaml:"files"`
	StorageVersion int               `yaml:"storage-version"`
	Limits         Limits            `yaml:"limits"`
	Grants         Grants            `yaml:"grants"`
	Contributes    Contributes       `yaml:"contributes"`
	Events         Events            `yaml:"events"`
	Schedule       []ScheduleEntry   `yaml:"schedule"`
	Provides       []string          `yaml:"provides"`
	Uses           []Use             `yaml:"uses"`
}

type Limits struct {
	MemoryMiB int            `yaml:"memory-mib"`
	CPUMs     map[string]int `yaml:"cpu-ms"`
}

type Use struct {
	Iface string `yaml:"iface"`
}

type Events struct {
	Subscribe   []string `yaml:"subscribe"`
	WatchIgnore []string `yaml:"watch-ignore"`
	Emit        []string `yaml:"emit"`
}

type ScheduleEntry struct {
	ID    string `yaml:"id"`
	Every string `yaml:"every"`
	While string `yaml:"while"`
}
