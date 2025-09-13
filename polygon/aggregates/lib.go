package aggregates

import (
	"polygon/currency"
)

type Aggregate struct {
	Open         currency.USD `json:"o"`
	Close        currency.USD `json:"c"`
	High         currency.USD `json:"h"`
	Low          currency.USD `json:"l"`
	Transactions uint64       `json:"t"`
	Volume       uint64       `json:"v"`
	VWAP         currency.USD `json:"vw"`
	OTC          bool         `json:"otc"`
}
