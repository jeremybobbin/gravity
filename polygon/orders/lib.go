package orders

import (
	"polygon/currency"
)

type Order struct {
	Price    currency.USD   `json:"price",omitempty`
	Size     int       `json:"size",omitempty`
}
