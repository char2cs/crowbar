package spec

import "slices"

type Descriptor struct {
	ID                  string                 `yaml:"id"`
	ProtocolVersion     *VersionRange          `yaml:"protocol_version"`
	Runtime             RuntimeSpec            `yaml:"runtime"`
	Events              EventTable             `yaml:"events"`
	Catalog             map[string]CallSpec    `yaml:"catalog"`
	Inject              []InjectSpec           `yaml:"inject"`
	DisplayName         string                 `yaml:"display_name"`
	Icon                string                 `yaml:"icon"`
	SignIn              string                 `yaml:"sign_in"`
	Spawn               SpawnSpec              `yaml:"spawn"`
	Session             SessionSpec            `yaml:"session"`
	ConfigInjection     InjectSteps            `yaml:"config_injection"`
	HooksInjection      InjectSteps            `yaml:"hooks_injection"`
	MCPInject           InjectSteps            `yaml:"mcp_injection"`
	MCPWire             MCPWireSpec            `yaml:"mcp_wire"`
	AddDirs             InjectSteps            `yaml:"add_dirs"`
	ContextInject       InjectSteps            `yaml:"context_inject"`
	ResumeContextInject InjectSteps            `yaml:"resume_context_inject"`
	Presentation        PresentationSpec       `yaml:"presentation"`
	Model               *ModelSpec             `yaml:"model"`
	Effort              *EffortSpec            `yaml:"effort"`
	PermissionLevels    *PermissionSpec        `yaml:"permission_levels"`
	Telemetry           *TelemetrySpec         `yaml:"telemetry"`
	TerminalPrompts     []TerminalPromptSpec   `yaml:"terminal_prompts"`
	TerminalNotices     []TerminalNoticeSpec   `yaml:"terminal_notices"`
	InjectedPrompts     []InjectedPromptSpec   `yaml:"injected_prompts"`
	NotEmitted          []string               `yaml:"not_emitted"`
	Surfaces            map[string]SurfaceSpec `yaml:"surfaces"`
}

func (d *Descriptor) TransportFor(event string) string {
	if declared, ok := d.Events[event]; ok && declared.Transport != "" {
		return declared.Transport
	}
	return d.Runtime.Transport
}

func (d *Descriptor) DeclaredEvents() (out []string) {
	for name, event := range d.Events {
		if event.Out.Empty() {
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
