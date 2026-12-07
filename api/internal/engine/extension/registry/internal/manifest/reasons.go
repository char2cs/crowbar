package manifest

const (
	reasonRequired   = "is required"
	reasonOneOf      = "must be one of %s"
	reasonDuplicate  = "%q is declared twice"
	reasonUnknownRef = "refers to %q, which is not declared"
	reasonToken      = "must be letters, digits, dot, dash or underscore"
)

const (
	keyDocument = "document"
	keyManifest = "manifest"
	keyID       = "id"
	keyName     = "name"
	keyVersion  = "version"
	keyAuthor   = "author"
	keyDesc     = "description"
	keyWorld    = "world"
	keyWasm     = "wasm"
	keyUI       = "ui"
	keyFiles    = "files"
	keyStorage  = "storage-version"
	keyLimits   = "limits"
	keyGrants   = "grants"
	keyEvents   = "events"
	keySchedule = "schedule"
	keyProvides = "provides"
	keyUses     = "uses"
	keyContrib  = "contributes"
)
