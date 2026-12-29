package prompt

const GhostFaint = "faint"

type ComposerSpec struct {
	RowPrefix string      `yaml:"row_prefix"`
	Ghost     string      `yaml:"ghost"`
	AtWork    *AtWorkSpec `yaml:"at_work"`
}
