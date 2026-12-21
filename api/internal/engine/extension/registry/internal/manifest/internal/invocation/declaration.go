package invocation

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
)

type Declaration struct {
	ID        string        `yaml:"id"`
	Surface   string        `yaml:"surface"`
	Placement string        `yaml:"placement"`
	Label     string        `yaml:"label"`
	Icon      string        `yaml:"icon"`
	Tooltip   string        `yaml:"tooltip"`
	Order     string        `yaml:"order"`
	Parent    string        `yaml:"parent"`
	On        string        `yaml:"on"`
	Input     *Input        `yaml:"input"`
	Hold      bool          `yaml:"hold"`
	Retry     bool          `yaml:"retry"`
	Opens     *open.Targets `yaml:"opens"`
	Confirm   *Confirm      `yaml:"confirm"`
}
