package discovery

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const splitPartCount = 2

type Selection struct {
	Model           string
	Effort          string
	PermissionLevel string
}

func Models(d *descriptor.Descriptor) []string {
	if d == nil || d.Model == nil {
		return nil
	}
	return append([]string(nil), d.Model.Available...)
}

func ModelParts(
	d *descriptor.Descriptor,
	id string,
) map[string]string {
	if !declaresSplit(d) {
		return nil
	}
	split := d.Model.IDSplit
	head, tail, found := strings.Cut(id, split.Sep)
	if !found || len(split.Names) < splitPartCount {
		return nil
	}
	return map[string]string{split.Names[0]: head, split.Names[1]: tail}
}

func declaresSplit(d *descriptor.Descriptor) bool {
	return d != nil && d.Model != nil && d.Model.IDSplit != nil
}
