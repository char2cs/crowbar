package spec

const (
	InputPaste       = "paste"
	DuringTurn       = "turn"
	DuringCompaction = "compaction"
)

type PromptTypeSpec struct {
	Input         string             `yaml:"input"`
	Submit        string             `yaml:"submit"`
	Interrupt     string             `yaml:"interrupt"`
	AcceptsDuring []string           `yaml:"accepts_during"`
	SkipPrefixes  []string           `yaml:"skip_prefixes"`
	SkipSuffixes  []string           `yaml:"skip_suffixes"`
	Composer      PromptComposerSpec `yaml:"composer"`
}
