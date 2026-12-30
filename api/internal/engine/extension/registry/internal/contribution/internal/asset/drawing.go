package asset

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

const (
	drawingMax = 8 << 10
	rootName   = "svg"
	drawingNS  = "http://www.w3.org/2000/svg"
	insideRef  = "#"
	insidePain = "url(#"
	anyPaint   = "url("
	escape     = `\`
)

func drawingElements() []string {
	return []string{
		rootName, "g", "path", "circle", "ellipse", "line", "polyline", "polygon", "rect", "title", "desc",
		"defs", "linearGradient", "radialGradient", "stop", "clipPath", "mask", "symbol", "use",
	}
}

func Drawing(
	data []byte,
) error {
	if len(data) > drawingMax {
		return fmt.Errorf("must be %d bytes at most", drawingMax)
	}
	if err := rooted(data); err != nil {
		return err
	}
	return plain(data)
}

func rooted(
	data []byte,
) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	roots := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("is not well formed xml: %w", err)
		}
		element, isElement := token.(xml.StartElement)
		if !isElement {
			continue
		}
		if element.Name.Local != rootName {
			return fmt.Errorf("must be an svg, not %q", element.Name.Local)
		}
		roots++
		if err = decoder.Skip(); err != nil {
			return fmt.Errorf("is not well formed xml: %w", err)
		}
	}
	if roots != 1 {
		return errors.New("must hold one svg")
	}
	return nil
}

func plain(
	data []byte,
) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("is not well formed xml: %w", err)
		}
		if err = checkToken(token); err != nil {
			return err
		}
	}
}

func checkToken(
	token xml.Token,
) error {
	switch item := token.(type) {
	case xml.StartElement:
		return checkElement(item)
	case xml.Directive:
		return errors.New("must not hold a DOCTYPE or another directive")
	case xml.ProcInst:
		return checkInstruction(item)
	}
	return nil
}

func checkInstruction(
	instruction xml.ProcInst,
) error {
	if instruction.Target != "xml" {
		return fmt.Errorf("must not hold the instruction %q", instruction.Target)
	}
	return nil
}

func checkElement(
	element xml.StartElement,
) error {
	space := element.Name.Space
	foreign := space != "" && space != drawingNS
	if foreign || !slices.Contains(drawingElements(), element.Name.Local) {
		return fmt.Errorf("must be a plain drawing, without the element %q", element.Name.Local)
	}
	for _, attribute := range element.Attr {
		if err := checkAttribute(attribute); err != nil {
			return err
		}
	}
	return nil
}

func checkAttribute(
	attribute xml.Attr,
) error {
	name := strings.ToLower(attribute.Name.Local)
	value := strings.ToLower(attribute.Value)
	handler := strings.HasPrefix(name, "on") || name == "base"
	if handler {
		return fmt.Errorf("must be a plain drawing, without %q", attribute.Name.Local)
	}
	leaves := name == "href" && !strings.HasPrefix(value, insideRef)
	painted := strings.Count(value, anyPaint) != strings.Count(value, insidePain)
	outside := leaves || painted || strings.Contains(value, escape)
	if outside {
		return fmt.Errorf("must not link outside itself, as %q does", attribute.Name.Local)
	}
	return nil
}
