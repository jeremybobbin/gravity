package quotes

import (
	"polygon/currency"
	"time"
)

type Quote struct {
	Exchange int          `json:"exchange"`
	Price    currency.USD `json:"price"`
	Size     int          `json:"size"`
	Time     time.Time    `json:"time"`
}
