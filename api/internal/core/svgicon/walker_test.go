package svgicon

import (
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWalker_FinishNeedsARoot(t *testing.T) {
	w := newWalker(buildRules())
	require.ErrorIs(t, w.finish(), ErrUnsafe)

	require.NoError(t, w.visit(xml.StartElement{Name: xml.Name{Local: "svg"}}))
	require.NoError(t, w.visit(xml.EndElement{Name: xml.Name{Local: "svg"}}))
	assert.NoError(t, w.finish())
}

type startCase struct {
	name    string
	el      xml.StartElement
	wantErr error
}

func TestWalker_Start(t *testing.T) {
	cases := []startCase{
		{name: "svg root", el: xml.StartElement{Name: xml.Name{Local: "svg"}}},
		{name: "other root", el: xml.StartElement{Name: xml.Name{Local: "g"}}, wantErr: ErrUnsafe},
		{name: "foreign namespace", el: xml.StartElement{Name: xml.Name{Space: "urn:x", Local: "svg"}}, wantErr: ErrUnsafe},
		{name: "allowed attribute", el: xml.StartElement{Name: xml.Name{Local: "svg"}, Attr: []xml.Attr{{Name: xml.Name{Local: "viewBox"}, Value: "0 0 1 1"}}}},
		{name: "event handler", el: xml.StartElement{Name: xml.Name{Local: "svg"}, Attr: []xml.Attr{{Name: xml.Name{Local: "onload"}, Value: "x"}}}, wantErr: ErrUnsafe},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, newWalker(buildRules()).start(tc.el), tc.wantErr)
		})
	}
}

func TestWalker_CheckValue(t *testing.T) {
	cases := []struct {
		name    string
		attr    string
		value   string
		wantErr error
	}{
		{name: "color function", attr: "fill", value: "rgb(1, 2, 3)"},
		{name: "same document url", attr: "fill", value: "url(#g)"},
		{name: "external url", attr: "fill", value: "url(https://example.com/x)", wantErr: ErrUnsafe},
		{name: "url in style", attr: "style", value: "fill:url(#g)", wantErr: ErrUnsafe},
		{name: "transform function", attr: "transform", value: "rotate(45)"},
		{name: "color function in transform", attr: "transform", value: "rgb(1,2,3)", wantErr: ErrUnsafe},
		{name: "css escape", attr: "style", value: `fill:u\72l(x)`, wantErr: ErrUnsafe},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attr := xml.Attr{Name: xml.Name{Local: tc.attr}, Value: tc.value}
			require.ErrorIs(t, newWalker(buildRules()).checkValue(attr), tc.wantErr)
		})
	}
}
