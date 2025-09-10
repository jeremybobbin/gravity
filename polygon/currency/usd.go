package currency

import (
	"fmt"
)

type USD uint64

const (
	Cent   USD = 10
	Dollar USD = 1000
)

func USDFromFloat(f float64) USD {
	return USD(f * float64(Dollar))
}

func (n USD) Dollars() float64 {
	return float64(n) / float64(Dollar)
}

func (n USD) Cents() float64 {
	return float64(n) / float64(Cent)
}

func (n USD) String() string {
	if n%Dollar == 0 {
		return fmt.Sprintf("$%d", n/Dollar)
	} else {
		return fmt.Sprintf("$%d.%02d", n/Dollar, (n%Dollar)/Cent)
	}
}
