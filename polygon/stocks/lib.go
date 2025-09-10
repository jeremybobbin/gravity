package stocks

type Stock string

func (s Stock) Symbol() string {
	return string(s)
}
