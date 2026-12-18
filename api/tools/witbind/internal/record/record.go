package record

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

func Emit(
	w *writer.Writer,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	members := genMembersOf(layout, e.Type)
	if e.Lift {
		w.Function(writer.SigLiftFlat, e, genMemberLines(members, genLiftFlatLine)+genReturnVNil)
		w.Function(writer.SigLoadMem, e, genMemberLines(members, genLoadMemLine)+genReturnVNil)
	}
	if e.Lower {
		w.Function(writer.SigLowerFlat, e, genMemberLines(members, genLowerFlatLine)+genReturnNil)
		w.Function(writer.SigStoreMem, e, genMemberLines(members, genStoreMemLine)+genReturnNil)
	}
}

func genMemberLines(
	members []recordMember,
	line func(recordMember) string,
) string {
	var builder strings.Builder
	for _, member := range members {
		builder.WriteString(line(member))
	}
	return builder.String()
}

func genLiftFlatLine(member recordMember) string {
	return fmt.Sprintf(genFieldLiftFlat, member.Go, member.Key)
}

func genLoadMemLine(member recordMember) string {
	return fmt.Sprintf(genFieldLoadMem, member.Go, member.Key, member.Offset)
}

func genLowerFlatLine(member recordMember) string {
	return fmt.Sprintf(genFieldLowerFlat, member.Key, member.Go)
}

func genStoreMemLine(member recordMember) string {
	return fmt.Sprintf(genFieldStoreMem, member.Key, member.Offset, member.Go)
}
