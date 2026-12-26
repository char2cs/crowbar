package hello

const (
	APIRevision       = 1
	MinClientRevision = 1
	WitWorld          = "crowbar:extension@1.0.0"
	FeaturePaneModal  = "pane-modal"
	FeatureConstraint = "constraints"
)

const (
	helloPath        = "/v1/hello"
	legacyPattern    = "/v0/*path"
	revisionParam    = "client-revision"
	featuresParam    = "features"
	featureSeparator = ","
	badRevisionText  = "client-revision must be a non-negative integer"
)
