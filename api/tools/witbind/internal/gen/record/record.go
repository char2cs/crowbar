package record

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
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
	return fmt.Sprintf(genFieldLiftFlat, member.Go, typing.Call(typing.OpLiftFlat, member.Key))
}

func genLoadMemLine(member recordMember) string {
	return fmt.Sprintf(genFieldLoadMem, member.Go, typing.Call(typing.OpLoadMem, member.Key), member.Offset)
}

func genLowerFlatLine(member recordMember) string {
	return fmt.Sprintf(genFieldLowerFlat, typing.Call(typing.OpLowerFlat, member.Key), member.Go)
}

func genStoreMemLine(member recordMember) string {
	return fmt.Sprintf(genFieldStoreMem, typing.Call(typing.OpStoreMem, member.Key), member.Offset, member.Go)
}
