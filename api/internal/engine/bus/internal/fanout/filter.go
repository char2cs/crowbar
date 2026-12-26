package fanout

type Filter func(
	event Event,
) (
	wanted bool,
)
