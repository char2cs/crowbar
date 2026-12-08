package containment

type CrashCounters struct {
	Calls     uint64
	Timeouts  uint64
	Crashes   uint64
	LastLimit CrashLimit
}
