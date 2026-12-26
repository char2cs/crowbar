package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
)

const DeliveryRestartTUI = "restart_tui"

type SubmitSpec struct {
	Strategy      string             `yaml:"strategy"`
	Fresh         inject.Steps       `yaml:"fresh"`
	Resume        inject.Steps       `yaml:"resume"`
	LeadingSigils *LeadingSigilsSpec `yaml:"leading_sigils"`
	Type          *TypeSpec          `yaml:"type"`
}
