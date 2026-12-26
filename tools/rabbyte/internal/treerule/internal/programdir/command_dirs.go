package programdir

func Command() []string {
	return []string{
		"cmd/crowbar/client",
		"cmd/crowbar/descriptor",
		"cmd/crowbar/ext",
		"cmd/crowbar/ext/internal/output",
		"cmd/crowbar/ext/internal/transport",
		"cmd/crowbar/pair",
		"cmd/crowbar/paths",
		"cmd/crowbar/relay",
		"cmd/crowbar/serve",
		"cmd/crowbar/serve/internal/hook",
		"cmd/crowbar/serve/internal/hook/internal/clock",
		"cmd/crowbar/serve/internal/hook/internal/crash",
		"cmd/crowbar/serve/internal/hook/internal/exit",
		"cmd/crowbar/serve/internal/hook/internal/probe",
		"cmd/crowbar/serve/internal/hook/internal/proxy",
	}
}
