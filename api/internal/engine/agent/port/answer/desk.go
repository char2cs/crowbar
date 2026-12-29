package answer

type Desk interface {
	Hold(
		prompt Prompt,
	) Delivery
}
