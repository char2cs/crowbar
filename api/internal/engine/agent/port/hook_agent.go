package port

type HookAgent struct {
	Parser    HookParser
	Telemetry TelemetryParser
	Answers   AnswerRenderer
	Prompts   PromptTraits
	Turns     TurnTraits
	Routing   EventRouting
}
