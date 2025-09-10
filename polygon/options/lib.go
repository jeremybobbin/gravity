package options

import (
	"encoding/json"
	"fmt"
	"polygon/currency"
	"strconv"
	"time"
)

type Sort int

const (
	None Sort = iota
	UnderlyingTicker
	ExpirationDate
	StrikePrice
)

func (s Sort) String() string {
	switch s {
	case UnderlyingTicker:
		return "underlying_ticker"
	case ExpirationDate:
		return "expiration_date"
	case StrikePrice:
		return "strike_price"
	default:
		return ""
	}
}

type Type rune

const (
	Any   Type = 0
	Put        = 'P'
	Call       = 'C'
	Other      = 'O'
)

func (t Type) String() string {
	switch t {
	case Put:
		return "Put"
	case Call:
		return "Call"
	case Other:
		return "Other"
	default:
		return ""
	}
}

func (t Type) MarshalJSON() ([]byte, error) {
	var s string
	switch t {
	case Put:
		s = "P"
	case Call:
		s = "C"
	case Other:
		s = "O"
	default:
		return nil, fmt.Errorf("fuck")
	}

	return json.Marshal(s)
}

// options contract ticker
// ticker example string O:SPY251219C00650000
type Option struct {
	Type       Type         `json:"type"`
	Strike     currency.USD `json:"strike"`
	Expiration time.Time    `json:"expiration"`
}

func (o Option) String() string {
	return fmt.Sprintf("%4v with strike %8v expiring %s",
		o.Type,
		o.Strike,
		o.Expiration.Format("01-02-06"))
}

func (o Option) Ticker(symbol string) string {
	return fmt.Sprintf("O:%s%s%c%08d", symbol, o.Expiration.Format("060102"), byte(o.Type), int64(o.Strike))
}

func FromString(s string) (symbol string, o Option, err error) {
	// O: (2), date (6), contract type (1), strike price (9),
	min := 2 + 6 + 1 + 9
	if len(s) < min+1 { // min + 1: shortest ticker is 1 char
		err = fmt.Errorf("options string '%s' is too short: %d - should be at least %d", s, len(s), min+1)
		return
	} else if len(s) > min+4 { // min + 1: longest ticker is 4 chars
		err = fmt.Errorf("options string '%s' is too long: %d - should be less than %d", s, len(s))
		return
	}

	n, err := strconv.Atoi(s[len(s)-8:])
	if err != nil {
		err = fmt.Errorf("could not parse strike price from option string '%s': %s", s, err.Error())
		return
	} else {
		o.Strike = currency.USD(n)
	}

	s = s[:len(s)-8]

	t := Type(s[len(s)-1])
	switch t {
	case 'C', 'P', 'O':
		o.Type = t
	default:
		err = fmt.Errorf("could not parse option contract type ('%c') from option string '%s'", o.Type, s)
		return
	}

	s = s[:len(s)-1]
	o.Expiration, err = time.Parse("060102", s[len(s)-6:])
	if err != nil {
		return
	}

	s = s[:len(s)-6]
	if s[:2] != "O:" {
		err = fmt.Errorf("options string '%s' has unexpected prefix '%s'", s, s[:2])
	}

	symbol = s[2:]

	return
}
