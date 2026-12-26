package svgicon

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type walker struct {
	rules  *rules
	open   []string
	rooted bool
}

func (w *walker) visit(
	tok xml.Token,
) error {
	switch t := tok.(type) {
	case xml.StartElement:
		return w.start(t)
	case xml.EndElement:
		w.open = w.open[:len(w.open)-1]
		return nil
	case xml.CharData:
		return w.text(t)
	default:
		return fmt.Errorf("%w: unexpected %T", ErrUnsafe, tok)
	}
}

func (w *walker) start(
	el xml.StartElement,
) error {
	name := el.Name.Local
	switch {
	case len(w.open) == 0 && (w.rooted || name != "svg"):
		return fmt.Errorf("%w: the document must be a single <svg> element", ErrUnsafe)
	case len(w.open) > 0 && w.rules.textOnly[w.open[len(w.open)-1]]:
		return fmt.Errorf("%w: <%s> may hold only text", ErrUnsafe, w.open[len(w.open)-1])
	case !w.rules.elements[name] || (el.Name.Space != "" && el.Name.Space != svgNamespace):
		return fmt.Errorf("%w: element <%s> is not allowed", ErrUnsafe, qualified(el.Name))
	}
	for _, attr := range el.Attr {
		if err := w.checkAttribute(attr); err != nil {
			return err
		}
	}
	w.rooted = true
	w.open = append(w.open, name)
	return nil
}

func (w *walker) text(
	data xml.CharData,
) error {
	if strings.TrimSpace(string(data)) == "" {
		return nil
	}
	if len(w.open) > 0 && w.rules.textOnly[w.open[len(w.open)-1]] {
		return nil
	}
	return fmt.Errorf("%w: text is allowed only inside <title> and <desc>", ErrUnsafe)
}

func (w *walker) finish() error {
	if !w.rooted {
		return fmt.Errorf("%w: no <svg> element", ErrUnsafe)
	}
	return nil
}

func newWalker(
	r *rules,
) *walker {
	return &walker{rules: r}
}

func (w *walker) checkAttribute(
	attr xml.Attr,
) error {
	name := qualified(attr.Name)
	switch {
	case strings.HasPrefix(strings.ToLower(attr.Name.Local), "on"):
		return fmt.Errorf("%w: event handler %s is not allowed", ErrUnsafe, name)
	case attr.Name.Space == "" && attr.Name.Local == "xmlns":
		return expectValue(attr, svgNamespace)
	case attr.Name.Space == "xmlns" && attr.Name.Local == "xlink":
		return expectValue(attr, xlinkNamespace)
	case attr.Name.Local == "href" && isHrefSpace(attr.Name.Space):
		return w.checkHref(attr)
	case attr.Name.Space != "" || !w.isAllowedAttribute(attr.Name.Local):
		return fmt.Errorf("%w: attribute %s is not allowed", ErrUnsafe, name)
	}
	return w.checkValue(attr)
}

func (w *walker) isAllowedAttribute(
	local string,
) bool {
	return w.rules.attributes[local] || strings.HasPrefix(local, "stroke-")
}

func (w *walker) checkHref(
	attr xml.Attr,
) error {
	if !w.rules.sameDocumentRef.MatchString(attr.Value) {
		return fmt.Errorf("%w: %s may only reference an element of the icon itself (#id)", ErrUnsafe, qualified(attr.Name))
	}
	return nil
}

func (w *walker) checkValue(
	attr xml.Attr,
) error {
	name := attr.Name.Local
	if strings.ContainsAny(attr.Value, `\@`) {
		return fmt.Errorf("%w: %s may not hold CSS escapes or at-rules", ErrUnsafe, name)
	}
	for _, at := range w.rules.cssFunction.FindAllStringSubmatchIndex(attr.Value, -1) {
		fn := attr.Value[at[2]:at[3]]
		if !w.allowedFunction(name, fn, attr.Value[at[2]:]) {
			return fmt.Errorf("%w: %s may not call %s()", ErrUnsafe, name, fn)
		}
	}
	return nil
}

func (w *walker) allowedFunction(
	attr string,
	fn string,
	call string,
) bool {
	if w.rules.transformAttributes[attr] {
		return w.rules.transformFunctions[fn]
	}
	if strings.EqualFold(fn, "url") {
		return attr != "style" && w.rules.sameDocumentURL.MatchString(call)
	}
	return w.rules.colorFunctions[strings.ToLower(fn)]
}
