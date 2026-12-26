package answerrender

type Denier interface {
	ToolDenial(
		reason string,
	) (
		string,
		bool,
	)
}
