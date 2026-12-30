package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/alarm"
)

type AlarmTimer = alarm.Timer

func NewAlarm() (
	timer AlarmTimer,
	err error,
) {
	return alarm.New()
}
