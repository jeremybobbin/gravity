package aggregates

import (
	"polygon/currency"
)

type Aggregate struct {
	Open         currency.USD `json:"o",omitempty`
	Close        currency.USD `json:"c",omitempty`
	High         currency.USD `json:"h",omitempty`
	Low          currency.USD `json:"l",omitempty`
	Transactions uint64       `json:"t",omitempty`
	Volume       uint64       `json:"v",omitempty`
	VWAP         currency.USD `json:"vw",omitempty`
	OTC          bool         `json:"otc",omitempty`
}
