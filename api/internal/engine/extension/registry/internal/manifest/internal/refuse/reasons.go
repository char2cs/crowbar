package refuse

const (
	reasonRequired  = "is required"
	reasonOneOf     = "must be one of %s"
	reasonDuplicate = "%q is declared twice"
	ReasonToken     = "must be letters, digits, dot, dash or underscore"
)

const (
	KeyDocument = "document"
	KeyManifest = "manifest"
	KeyID       = "id"
	KeyName     = "name"
	KeyVersion  = "version"
	KeyAuthor   = "author"
	KeyDesc     = "description"
	KeyWorld    = "world"
	KeyWasm     = "wasm"
	KeyUI       = "ui"
	KeyFiles    = "files"
	KeyStorage  = "storage-version"
	KeyLimits   = "limits"
	KeyGrants   = "grants"
	KeyEvents   = "events"
	KeySchedule = "schedule"
	KeyProvides = "provides"
	KeyUses     = "uses"
	KeyContrib  = "contributes"
)
