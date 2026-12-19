package runtime

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

const (
	DeleteConsentKeepWorkAtRisk    = wacogo.DeleteConsentKeepWorkAtRisk
	DeleteConsentDiscardWorkAtRisk = wacogo.DeleteConsentDiscardWorkAtRisk
)

const (
	ConstrainedOpMove      = wacogo.ConstrainedOpMove
	ConstrainedOpFileWrite = wacogo.ConstrainedOpFileWrite
	EffectDeny             = wacogo.EffectDeny
	EffectRun              = wacogo.EffectRun
	LogLevelDebug          = wacogo.LogLevelDebug
	LogLevelInfo           = wacogo.LogLevelInfo
	LogLevelWarn           = wacogo.LogLevelWarn
	LogLevelError          = wacogo.LogLevelError
	ToneNeutral            = wacogo.ToneNeutral
	ToneMuted              = wacogo.ToneMuted
	TonePositive           = wacogo.TonePositive
	ToneNegative           = wacogo.ToneNegative
	ToneWarning            = wacogo.ToneWarning
	ToneAccent             = wacogo.ToneAccent
)
