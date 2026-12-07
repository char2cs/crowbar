package manifest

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

func Parse(data []byte) (
	parsed Manifest,
	err error,
) {
	if err = checkGate(data); err != nil {
		return Manifest{}, err
	}
	if parsed, err = decode(data); err != nil {
		return Manifest{}, err
	}
	if err = validate(parsed); err != nil {
		return Manifest{}, err
	}
	return parsed, nil
}
