package scan

import "reflect"

type Outline struct {
	text  []byte
	hunks []HunkShape
	files []heldFile
}

func (o *Outline) add(file FileOutline) {
	o.files = append(o.files, heldFile{
		path:      len(file.Path),
		oldPath:   len(file.OldPath),
		oldMode:   len(file.OldMode),
		newMode:   len(file.NewMode),
		hunks:     len(file.Hunks),
		isPartial: file.IsPartial,
		isBinary:  file.IsBinary,
	})
	o.hunks = append(o.hunks, file.Hunks...)
	for _, part := range []string{file.Path, file.OldPath, file.OldMode, file.NewMode} {
		o.text = append(o.text, part...)
	}
}

func (o Outline) Size() int {
	files := len(o.files) * int(reflect.TypeFor[heldFile]().Size())
	hunks := len(o.hunks) * int(reflect.TypeFor[HunkShape]().Size())
	return len(o.text) + files + hunks
}

func (o Outline) Files() (files []FileOutline) {
	files = make([]FileOutline, len(o.files))
	text, hunks := o.text, o.hunks
	take := func(size int) (part string) {
		part, text = string(text[:size]), text[size:]
		return part
	}
	for i, held := range o.files {
		files[i] = FileOutline{
			Path:      take(held.path),
			OldPath:   take(held.oldPath),
			OldMode:   take(held.oldMode),
			NewMode:   take(held.newMode),
			Hunks:     append([]HunkShape{}, hunks[:held.hunks]...),
			IsPartial: held.isPartial,
			IsBinary:  held.isBinary,
		}
		hunks = hunks[held.hunks:]
	}
	return files
}
