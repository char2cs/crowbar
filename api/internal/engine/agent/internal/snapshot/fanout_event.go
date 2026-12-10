package snapshot

type FanoutEvent struct {
	Announcement *Announcement
	Telemetry    *TelemetryUpdate
}
