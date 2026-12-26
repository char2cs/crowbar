package payload

type PatchSpec struct {
	Unified  string `yaml:"unified"`
	Items    string `yaml:"items"`
	OldStart string `yaml:"old_start"`
	NewStart string `yaml:"new_start"`
	Lines    string `yaml:"lines"`
}
