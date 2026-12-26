package svgicon

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Validator struct {
	rules *rules
}

func NewValidator() *Validator {
	return &Validator{rules: buildRules()}
}

var ErrUnsafe = errors.New("svgicon: not plain SVG")

const (
	svgNamespace   = "http://www.w3.org/2000/svg"
	xlinkNamespace = "http://www.w3.org/1999/xlink"
)

func (v *Validator) Validate(
	icon string,
) error {
	if strings.Contains(icon, "<!") || strings.Contains(icon, "<?") {
		return fmt.Errorf("%w: comments, CDATA, doctypes and processing instructions are not allowed", ErrUnsafe)
	}
	decoder := xml.NewDecoder(strings.NewReader(icon))
	w := newWalker(v.rules)
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return w.finish()
		}
		if err != nil {
			return fmt.Errorf("%w: %w", ErrUnsafe, err)
		}
		if err := w.visit(tok); err != nil {
			return err
		}
	}
}

func isHrefSpace(
	space string,
) bool {
	return space == "" || space == "xlink" || space == xlinkNamespace
}

func expectValue(
	attr xml.Attr,
	want string,
) error {
	if attr.Value != want {
		return fmt.Errorf("%w: %s must be %q", ErrUnsafe, qualified(attr.Name), want)
	}
	return nil
}

func qualified(
	name xml.Name,
) string {
	if name.Space == "" {
		return name.Local
	}
	return name.Space + ":" + name.Local
}

func set(
	names ...string,
) (
	out map[string]bool,
) {
	out = make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}
