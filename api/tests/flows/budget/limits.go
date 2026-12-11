package budget

import "time"

const (
	Percentile     = 95
	ColdActivation = 150 * time.Millisecond
	InstallCompile = 5 * time.Second
	SlotFooter     = 150 * time.Millisecond
)
