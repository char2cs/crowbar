package contribution

type Set struct {
	Folders         Folders
	Decorations     []string
	Actions         []Action
	Handlers        []string
	Slots           []string
	Constraints     []string
	IDETabs         []IDETab
	Views           []View
	Sidebars        []Sidebar
	Modals          []Modal
	AttachmentTypes []AttachmentType
	BlockRenderers  []BlockRenderer
	Settings        []Setting
	SettingsPage    string
	Commands        []Command
	Tools           []Tool
	Events          Events
	Schedule        []ScheduleEntry
}
