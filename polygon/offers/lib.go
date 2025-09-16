package quotes

import (
	"polygon/currency"
)

type Offer struct {
	Price    currency.USD   `json:"price",omitempty`
	Size     int       `json:"size",omitempty`
}
