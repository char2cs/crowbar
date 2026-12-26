package spec

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/terminal"
)

type Descriptor struct {
	ID                  string                      `yaml:"id"`
	ProtocolVersion     *runtimespec.VersionRange   `yaml:"protocol_version"`
	Runtime             runtimespec.Spec            `yaml:"runtime"`
	Events              event.Table                 `yaml:"events"`
	Catalog             map[string]payload.CallSpec `yaml:"catalog"`
	Inject              []inject.Spec               `yaml:"inject"`
	DisplayName         string                      `yaml:"display_name"`
	Icon                string                      `yaml:"icon"`
	SignIn              string                      `yaml:"sign_in"`
	Spawn               session.SpawnSpec           `yaml:"spawn"`
	Session             session.Spec                `yaml:"session"`
	ConfigInjection     inject.Steps                `yaml:"config_injection"`
	HooksInjection      inject.Steps                `yaml:"hooks_injection"`
	MCPInject           inject.Steps                `yaml:"mcp_injection"`
	MCPWire             runtimespec.MCPWireSpec     `yaml:"mcp_wire"`
	AddDirs             inject.Steps                `yaml:"add_dirs"`
	ContextInject       inject.Steps                `yaml:"context_inject"`
	ResumeContextInject inject.Steps                `yaml:"resume_context_inject"`
	Presentation        surface.PresentationSpec    `yaml:"presentation"`
	Model               *modelspec.Spec             `yaml:"model"`
	Effort              *modelspec.EffortSpec       `yaml:"effort"`
	PermissionLevels    *surface.PermissionSpec     `yaml:"permission_levels"`
	Telemetry           *telemetry.Spec             `yaml:"telemetry"`
	TerminalPrompts     []terminal.PromptSpec       `yaml:"terminal_prompts"`
	TerminalNotices     []terminal.NoticeSpec       `yaml:"terminal_notices"`
	InjectedPrompts     []task.InjectedPromptSpec   `yaml:"injected_prompts"`
	NotEmitted          []string                    `yaml:"not_emitted"`
	Surfaces            map[string]surface.Spec     `yaml:"surfaces"`
}

func (d *Descriptor) TransportFor(declaredEvent string) string {
	if declared, ok := d.Events[declaredEvent]; ok && declared.Transport != "" {
		return declared.Transport
	}
	return d.Runtime.Transport
}

func (d *Descriptor) DeclaredEvents() (out []string) {
	for name, declaredEvent := range d.Events {
		if declaredEvent.Out.Empty() {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func (d *Descriptor) WireName(canonical string) string {
	ref, _ := d.Events[canonical].WireEvent()
	return ref.Name()
}

func (d *Descriptor) HookFormat() string { return d.Runtime.Hooks.Format }

func (d *Descriptor) RequiredPayloadFields() []string {
	return d.Runtime.Hooks.RequirePayloadFields
}
