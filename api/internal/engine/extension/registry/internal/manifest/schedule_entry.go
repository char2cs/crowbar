package manifest

type ScheduleEntry struct {
	ID    string `yaml:"id"`
	Every string `yaml:"every"`
	While string `yaml:"while"`
}
