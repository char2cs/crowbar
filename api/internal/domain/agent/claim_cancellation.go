package agent

type ClaimCancellation struct {
	Thread string `gorm:"primaryKey"`
	Owner  string
	Key    string
}

func (ClaimCancellation) TableName() string { return "agent_claim_cancellations" }
