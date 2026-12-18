package sequence

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

const (
	genSeqLiftFlat = "\tbase := uint32(in.Next())\n\tcount := uint32(in.Next())\n\treturn %s\n"
	genSeqLoadMem  = "\tbase, err := a.Read32(ptr)\n" + writer.CheckV +
		"\tcount, err := a.Read32(ptr + 4)\n" + writer.CheckV + "\treturn %s\n"
	genSeqLowerFlat = "\tbase, err := %s\n" + writer.CheckErr +
		"\tout.Put(uint64(base))\n\tout.Put(uint64(len(v)))\n\treturn nil\n"
	genSeqStoreMem = "\tbase, err := %s\n" + writer.CheckErr +
		"\tif err = a.Write32(ptr, base); err != nil {\n\t\treturn err\n\t}\n\treturn a.Write32(ptr+4, uint32(len(v)))\n"
)

const genListRead = `func readList%[1]s(a *abi.Ctx, base uint32, count uint32) (v []%[2]s, err error) {
	if err = a.Span(base, count, %[3]d); err != nil {
		return nil, err
	}
	v = make([]%[2]s, 0, count)
	for index := range count {
		item, err := LoadMem%[4]s(a, base+index*%[3]d)
		if err != nil {
			return nil, err
		}
		v = append(v, item)
	}
	return v, nil
}

`

const genListWrite = `func writeList%[1]s(a *abi.Ctx, v []%[2]s) (base uint32, err error) {
	base, err = a.Alloc(%[5]d, uint32(len(v))*%[3]d)
	if err != nil {
		return 0, err
	}
	for index, item := range v {
		if err = StoreMem%[4]s(a, base+uint32(index)*%[3]d, item); err != nil {
			return 0, err
		}
	}
	return base, nil
}

`
