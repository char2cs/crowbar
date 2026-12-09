package guest

type Routes struct {
	Actions    map[string]ActionFunc
	Tools      map[string]ToolFunc
	Events     map[string]EventFunc
	Slots      map[string]SlotFunc
	Serves     map[ServeKey]ServeFunc
	Migrations map[uint32]MigrateFunc
}
