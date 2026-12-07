package manager

type Option func(
	s *settings,
)

func WithLookPath(
	lookPath func(command string) (string, error),
) Option {
	return func(
		s *settings,
	) {
		s.lookPath = lookPath
	}
}
