package migration

import "time"

type legacyAgentChatTelemetry struct {
	ChatID     string    `gorm:"primaryKey" json:"chatId"`
	ReportJSON string    `json:"reportJson"`
	ObservedAt time.Time `json:"observedAt"`
}

func (legacyAgentChatTelemetry) TableName() string {
	return "agent_chat_telemetry"
}
