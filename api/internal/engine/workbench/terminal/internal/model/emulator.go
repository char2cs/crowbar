package model

type emulator struct {
	cellGrid
	wrapReader
	scrollbackReader
	cursorReader
	emulatorIO
	emulatorSetter
}

func emulatorOf[E interface {
	cellGrid
	wrapReader
	scrollbackReader
	cursorReader
	emulatorIO
	emulatorSetter
}](
	impl E,
) emulator {
	return emulator{
		cellGrid:         impl,
		wrapReader:       impl,
		scrollbackReader: impl,
		cursorReader:     impl,
		emulatorIO:       impl,
		emulatorSetter:   impl,
	}
}
