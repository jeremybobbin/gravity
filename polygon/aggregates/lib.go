package aggregates

import (
	"polygon/currency"
)

type Aggregate struct {
	Open         currency.USD
	Close        currency.USD
	High         currency.USD
	Low          currency.USD
	Transactions uint64
	Volume       uint64
	VWAP         currency.USD
	OTC          bool
}
