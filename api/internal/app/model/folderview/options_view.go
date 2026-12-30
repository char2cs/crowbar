package folderview

import "github.com/char2cs/crowbar/api/internal/domain/folder/option"

type OptionsView struct {
	NewestFirst bool   `json:"newestFirst,omitempty"`
	Folded      bool   `json:"folded,omitempty"`
	Fixed       bool   `json:"fixed,omitempty"`
	Attention   string `json:"attention,omitempty"`
	Flow        *struct {
		Ext string `json:"ext"`
		ID  string `json:"id"`
	} `json:"flow,omitempty"`
}

func OptionsViewOf(
	options option.Options,
) (
	view OptionsView,
) {
	view = OptionsView{
		NewestFirst: options.NewestFirst,
		Folded:      options.Folded,
		Fixed:       options.Fixed,
		Attention:   string(options.Attention),
	}
	if options.Flow.ID == "" {
		return view
	}
	view.Flow = &struct {
		Ext string `json:"ext"`
		ID  string `json:"id"`
	}{Ext: options.Flow.Extension.String(), ID: string(options.Flow.ID)}
	return view
}
