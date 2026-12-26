{ print }

$0 == "import (" {
	print "\t\"unsafe\""
	print "\t\"" module "/internal/host/handover\""
}

/^func wasmexport_[A-Za-z]+\((params|ctx) \*/ {
	match($0, /\((params|ctx) /)
	print "\tdefer handover.Free(unsafe.Pointer(" substr($0, RSTART + 1, RLENGTH - 2) "))"
}
