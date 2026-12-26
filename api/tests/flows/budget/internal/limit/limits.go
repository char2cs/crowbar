package limit

import (
	"time"
)

const (
	Percentile = 95
	Maximum    = 100
	mebibyte   = 1 << 20
)

const (
	coldStartLimit  = 400 * time.Millisecond
	snapshotLimit   = 30 * time.Millisecond
	subtitleLimit   = 1500 * time.Millisecond
	chatLimit       = 100 * time.Millisecond
	spawnLimit      = 300 * time.Millisecond
	promptLimit     = 20 * time.Millisecond
	deliveryLimit   = 250 * time.Millisecond
	activationLimit = 150 * time.Millisecond
	footerLimit     = 150 * time.Millisecond
	compileLimit    = 5 * time.Second
	migrationLimit  = 30 * time.Second
	idleLimit       = 10 * mebibyte
	activeLimit     = 64 * mebibyte
)

func ColdStart() Row {
	return within("engine cold start", coldStartLimit, Maximum)
}

func SidebarSnapshot() Row {
	return within("sidebar snapshot", snapshotLimit, Percentile)
}

func FileSubtitle() Row {
	return within("file change to subtitle", subtitleLimit, Percentile)
}

func ChatShown() Row {
	return within("action to chat shown", chatLimit, Percentile)
}

func RunnerSpawned() Row {
	return within("request to runner spawned", spawnLimit, Percentile)
}

func PromptOverhead() Row {
	return within("prompt overhead", promptLimit, Percentile)
}

func FactDelivery() Row {
	row := within("fact delivery", deliveryLimit, Percentile)
	row.Package, row.Test, row.Benchmark = "./internal/engine/bus", "BenchmarkPublishToDeliveryStaysWithinBudget", true
	return row
}

func IdleExtensions() Row {
	return atMost("idle extensions RSS", idleLimit)
}

func GitActive() Row {
	return atMost("git while active", activeLimit)
}

func ColdActivation() Row {
	return within("cold activation", activationLimit, Percentile)
}

func SlotFooter() Row {
	return within("new-thread footer slot", footerLimit, Percentile)
}

func InstallCompile() Row {
	return within("install-time compile", compileLimit, Percentile)
}

func Migration() Row {
	row := within("migration of 10,000 threads", migrationLimit, Maximum)
	row.Package, row.Test = "./tests/migration", "TestMigration_TenThousandThreadsWithinTheBudget"
	return row
}

func Rows() []Row {
	return []Row{
		ColdStart(),
		SidebarSnapshot(),
		FileSubtitle(),
		ChatShown(),
		RunnerSpawned(),
		PromptOverhead(),
		FactDelivery(),
		IdleExtensions(),
		GitActive(),
		ColdActivation(),
		SlotFooter(),
		InstallCompile(),
		Migration(),
	}
}

func within(
	name string,
	limit time.Duration,
	percentile int,
) Row {
	return Row{Name: name, Limit: int64(limit), Percentile: percentile}
}

func atMost(
	name string,
	bytes int64,
) Row {
	return Row{Name: name, Limit: bytes, Percentile: Maximum, Memory: true}
}
