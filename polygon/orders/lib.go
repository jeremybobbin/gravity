package orders

import (
	"polygon/currency"
)

type Type rune

const (
	Any   Type = 0
	Long       = 'L'
	Short      = 'S'
)

func (t Type) String() string {
	switch t {
	case Long:
		return "long"
	case Short:
		return "short"
	default:
		return "other"
	}
}

type Order struct {
	Price currency.USD `json:"price",omitempty`
	Size  int          `json:"size",omitempty`
}
