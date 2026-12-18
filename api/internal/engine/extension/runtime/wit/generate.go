package wit

//go:generate go run ../../../../../tools/witbind -wit ../../../../../wit/crowbar-extension@1 -out . -pkg wit -import github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit

//go:generate make -C ../testdata/guests all
