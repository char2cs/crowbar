package agent

import "time"

type ChatTelemetry struct {
	ChatID     string    `gorm:"primaryKey" json:"chatId"`
	ReportJSON string    `json:"reportJson"`
	ObservedAt time.Time `json:"observedAt"`
}

func (ChatTelemetry) TableName() string {
	return "agent_chat_telemetry"
}
