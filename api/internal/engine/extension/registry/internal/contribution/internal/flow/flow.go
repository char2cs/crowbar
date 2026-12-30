package flow

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"

func From(
	declared manifest.Flow,
) Declaration {
	return Declaration{
		ID:           declared.ID,
		Question:     declared.Question,
		Badge:        badgeFrom(declared.Badge),
		Instructions: declared.Instructions,
		Submit:       declared.Submit,
	}
}

func badgeFrom(
	declared *manifest.FlowBadge,
) *Badge {
	if declared == nil {
		return nil
	}
	return &Badge{Icon: declared.Icon, Label: declared.Label}
}
