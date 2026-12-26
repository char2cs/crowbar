package toolcall

type ToolEdit struct {
	EditBefore string `yaml:"edit_before"`
	EditAfter  string `yaml:"edit_after"`
	Patch      string `yaml:"patch"`
	PatchLines int    `yaml:"patch_lines"`
}
