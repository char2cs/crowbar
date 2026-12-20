package codec

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
)

func genEmitRecord(
	w *write.Emitter,
	geometry *layout.Layout,
	e *entry.Entry,
) {
	members := layout.MembersOf(geometry, e.Type)
	if e.Lift {
		w.Function(text.SigLiftFlat, e, genMemberLines(members, genLiftFlatLine)+text.ReturnVNil)
		w.Function(text.SigLoadMem, e, genMemberLines(members, genLoadMemLine)+text.ReturnVNil)
	}
	if e.Lower {
		w.Function(text.SigLowerFlat, e, genMemberLines(members, genLowerFlatLine)+text.ReturnNil)
		w.Function(text.SigStoreMem, e, genMemberLines(members, genStoreMemLine)+text.ReturnNil)
	}
}

func genMemberLines(
	members []layout.Member,
	line func(layout.Member) string,
) string {
	var builder strings.Builder
	for _, member := range members {
		builder.WriteString(line(member))
	}
	return builder.String()
}

func genLiftFlatLine(member layout.Member) string {
	return fmt.Sprintf(text.FieldLiftFlat, member.Go, member.Key)
}

func genLoadMemLine(member layout.Member) string {
	return fmt.Sprintf(text.FieldLoadMem, member.Go, member.Key, member.Offset)
}

func genLowerFlatLine(member layout.Member) string {
	return fmt.Sprintf(text.FieldLowerFlat, member.Key, member.Go)
}

func genStoreMemLine(member layout.Member) string {
	return fmt.Sprintf(text.FieldStoreMem, member.Key, member.Offset, member.Go)
}
