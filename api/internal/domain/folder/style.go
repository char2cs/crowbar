package folder

import "fmt"

type Style struct {
	Icon      string
	TitleFrom TitleFrom
	Font      Font
	Label     string
	Subtext   string
	View      string
}

func (s Style) check(
	operation string,
) error {
	if s.TitleFrom != "" {
		if _, err := ParseTitleFrom(string(s.TitleFrom)); err != nil {
			return fmt.Errorf("%s: %w", operation, err)
		}
	}
	if s.Font != "" {
		if _, err := ParseFont(string(s.Font)); err != nil {
			return fmt.Errorf("%s: %w", operation, err)
		}
	}
	return nil
}
