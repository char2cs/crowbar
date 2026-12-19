package artifact

func New(
	evidence Evidence,
	surface TelemetrySurface,
) Artifacts {
	return &artifactService{evidence: evidence, surface: surface}
}
