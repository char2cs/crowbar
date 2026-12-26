package store

import (
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

const (
	tableName   = "settings"
	idSeparator = "\x00"
)

type row struct {
	ID     string `gorm:"primaryKey"`
	Key    string `gorm:"index"`
	Prefix string `gorm:"index"`
	Space  string
	Raw    string
	Reset  bool `gorm:"not null;default:false"`
}

func (row) TableName() string {
	return tableName
}

func rowID(
	key domainsetting.Key,
	space string,
) string {
	return space + idSeparator + key.String()
}

func fromValue(v domainsetting.Value) row {
	return row{
		ID:     rowID(v.Key, v.Space),
		Key:    v.Key.String(),
		Prefix: v.Key.Prefix(),
		Space:  v.Space,
		Raw:    v.Raw,
		Reset:  v.Reset,
	}
}

func (r row) toValue() domainsetting.Value {
	return domainsetting.Value{
		Key:   domainsetting.Key(r.Key),
		Space: r.Space,
		Raw:   r.Raw,
		Reset: r.Reset,
	}
}
