package polygon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"log"
	"polygon/aggregates"
	"polygon/currency"
	"polygon/options"
	"strconv"
	"time"
)

type Client struct {
	Http *http.Client
	Key  string
}

type Response[T any] struct {
	NextURL      string `json:"next_url,omitempty"`
	Status       string `json:"status,omitempty"`
	RequestID    string `json:"request_id,omitempty"`
	Count        int    `json:"count,omitempty"`
	Message      string `json:"message,omitempty"`
	ErrorMessage string `json:"error,omitempty"`
	Results      T      `json:"results,omitempty"`
}

type Ticker struct {
	Active         bool      `json:"active"`
	Key            string    `json:"cik"`
	CompositeFIGI  string    `json:"composite_figi"`
	Currency       string    `json:"currency_name"`
	Updated        time.Time `json:"last_updated_utc"`
	Locale         string    `json:"locale"`
	Market         string    `json:"market"`
	Name           string    `json:"name"`
	Exchange       string    `json:"primary_exchange"`
	ShareClassFIGI string    `json:"share_class_figi"`
	Ticker         string    `json:"ticker"`
	Type           string    `json:"type"`
}

func NewClient(http *http.Client, key string) *Client {
	return &Client{
		Http: http,
		Key:  key,
	}
}

// takes 3*time.Minute for example & returns 3, "minute"
func TimeFactor(w time.Duration) (int, string, error) {
	var span string
	var v float64
	// year, quarter, month, week, day, hour, minute, second
	if v = w.Hours() / (24 * 365); math.Trunc(v) == v {
		span = "year"
	} else if v = w.Hours() / (24 * 30 * 3); math.Trunc(v) == v {
		span = "quarter"
	} else if v = w.Hours() / (24 * 30); math.Trunc(v) == v {
		span = "month"
	} else if v = w.Hours() / (24 * 7); math.Trunc(v) == v {
		span = "week"
	} else if v = w.Hours() / (24); math.Trunc(v) == v {
		span = "day"
	} else if v = w.Hours(); math.Trunc(v) == v {
		span = "hour"
	} else if v = w.Minutes(); math.Trunc(v) == v {
		span = "minute"
	} else if v = w.Seconds(); math.Trunc(v) == v {
		span = "second"
	} else {
		return 0, "", errors.New("sub-second candle width provided")
	}

	return int(v), span, nil
}

// w - you should be able to just say "5*time.Minute" for 5-minute candles, if dsc(descending) true, data is reversed
// context, channel, ticker, candle width, time window start, time window duration, adjusted, descending, limit
func Aggregates(c *Client, ctx context.Context, ch chan struct {
	time.Time
	aggregates.Aggregate
}, symbol string, w time.Duration, start time.Time, dur time.Duration, adj, dsc bool, limit int) error {
	// Polygon.io API aggregate
	type Aggregate struct {
		Close        float64 `json:"c,omitempty"`
		High         float64 `json:"h,omitempty"`
		Low          float64 `json:"l,omitempty"`
		Transactions int64   `json:"n,omitempty"`
		Open         float64 `json:"o,omitempty"`
		Timestamp    int64   `json:"t,omitempty"`
		Volume       float64 `json:"v,omitempty"`
		VWAP         float64 `json:"vw,omitempty"`
		OTC          bool    `json:"otc,omitempty"`
	}

	values := url.Values{}

	values.Set("apiKey", c.Key)

	if adj {
		values.Set("adjusted", "true")
	}

	if dsc {
		values.Set("sort", "dsc")
	} else {
		values.Set("sort", "asc")
	}

	if limit > 0 {
		values.Set("limit", strconv.Itoa(limit))
	}

	mult, span, err := TimeFactor(w)
	if err != nil {
		return fmt.Errorf("unknown candle width provided to aggregates query: %w", err)
	}

	url := fmt.Sprintf("https://api.polygon.io/v2/aggs/ticker/%s/range/%d/%s/%s/%s?%s",
		symbol,
		mult,
		span,
		start.Format("2006-01-02"),
		start.Add(dur).Format("2006-01-02"),
		values.Encode())


	for i, j := 0, 0; ; i++ {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}

		res, err := c.Http.Do(req)
		if err != nil {
			//return fmt.Errorf("error making request(#%d) to polygon API: %w", i+1, err)
			return err
		}

		dec := json.NewDecoder(res.Body)

		var r Response[json.RawMessage]
		if err = dec.Decode(&r); err != nil {
			return fmt.Errorf("failed to decode metadata in response(#%d) from polygon API: %w", i+1, err)
		} else if r.ErrorMessage != "" {
			return fmt.Errorf("error from polygon API(#%d): %s", i+1, r.ErrorMessage)
		}

		dec = json.NewDecoder(bytes.NewReader(r.Results))

		t, err := dec.Token()

		if (err != nil && err != io.EOF) || (err == nil && t != json.Delim('[')) {
			return fmt.Errorf("failed to decode results in response(#%d) from polygon API: %w", i+1, err)
		}

		var agg Aggregate
		var entry struct {
			time.Time
			aggregates.Aggregate
		}
		for dec.More() {
			err = dec.Decode(&agg)
			if err != nil {
				return fmt.Errorf("failed to decode aggregate(#%d) from request(#%d) from polygon API: %w", i+1, j+1, err)
			}
			entry = struct {
				time.Time
				aggregates.Aggregate
			}{
				time.UnixMilli(agg.Timestamp),
				aggregates.Aggregate{
					Open:         currency.USDFromFloat(agg.Open),
					Close:        currency.USDFromFloat(agg.Close),
					High:         currency.USDFromFloat(agg.High),
					Low:          currency.USDFromFloat(agg.Low),
					Transactions: uint64(agg.Transactions),
					Volume:       uint64(agg.Volume),
					VWAP:         currency.USD(agg.VWAP),
					OTC:          agg.OTC,
				},
			}
			select {
			// TODO: deserialize as aggregates.Aggregate:
			case ch <- entry:
				j++
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		if r.NextURL == "" {
			break
		} else {
			url = fmt.Sprintf("%s&apiKey=%s", r.NextURL, c.Key) // clown face
		}
	}

	return nil
}

// w - you should be able to just say "5*time.Minute" for 5-minute candles, if dsc(descending) true, data is reversed
// context, channel, ticker, option contract type(call/put), strike(& peak) expiration range, start & dur(expiration range duration), sort attribute, descending, limit
// optionals:
func Options(c *Client, ctx context.Context, ch chan options.Option, ticker string, kind options.Type, strike, peak int, start, end time.Time, attr options.Sort, dsc bool, limit int) error {
	log.Println("options:", ticker, strike, start, end)

	// An underlying or deliverable associated with an option contract.
	type Underlying struct {
		Amount     float64 `json:"amount,omitempty"`
		Type       string  `json:"type,omitempty"`
		Underlying string  `json:"underlying,omitempty"`
	}

	// OptionsContract contains detailed information on a specified options contract.
	type OptionsContract struct {
		AdditionalUnderlyings []Underlying `json:"additional_underlyings,omitempty"`
		CFI                   string       `json:"cfi,omitempty"`
		Correction            int32        `json:"correction,omitempty"`
		ExerciseStyle         string       `json:"exercise_style,omitempty"`
		PrimaryExchange       string       `json:"primary_exchange,omitempty"`
		SharesPerContract     float64      `json:"shares_per_contract,omitempty"`
		Ticker                string       `json:"ticker,omitempty"`
		ContractType          string       `json:"contract_type,omitempty"`
		StrikePrice           float64      `json:"strike_price,omitempty"`
		ExpirationString      string       `json:"expiration_date,omitempty"`
		UnderlyingTicker      string       `json:"underlying_ticker,omitempty"`
	}

	if ticker == "" {
		return fmt.Errorf("error parsing ticker string in options query: %s", ticker)
	}

	values := url.Values{}

	values.Set("apiKey", c.Key)
	values.Set("underlying_ticker", ticker)
	//values.Set("expired", "true")

	if attr != options.None {
		values.Set("sort", attr.String())
	}

	if dsc {
		values.Set("order", "dsc")
	} else {
		values.Set("order", "asc")
	}

	if kind != options.Any {
		values.Set("contract_type", kind.String())
	}

	// strike price
	if peak != 0 {
		values.Set("strike_price.gte", strconv.Itoa(strike))
		values.Set("strike_price.lte", strconv.Itoa(peak))
	} else if strike != 0 {
		values.Set("strike_price", strconv.Itoa(strike))
	}

	// expiration
	if start.IsZero() {
	} else {
		values.Set("expiration_date.gte", start.Format("2006-01-02"))
	}

	if end.IsZero() {
		//values.Set("expiration_date",     start.Format("2006-01-02"))
		//values.Set("expiration_date.gte", start.Format("2006-01-02"))
	} else {
		//values.Set("expiration_date.lte",   end.Format("2006-01-02"))
	}

	if limit > 0 {
		values.Set("limit", strconv.Itoa(limit))
	}

	// api.polygon.io/v3/reference/options/contracts/?underlying_ticker=SPY&contract_type=call&strike_price=436&expired=true&&apiKey=iYg_vHnH8uqb4SpOetyQDtOYUoVVGTcW
	url := fmt.Sprintf("https://api.polygon.io/v3/reference/options/contracts?%s", values.Encode())

	for i, j := 0, 0; ; i++ {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}

		res, err := c.Http.Do(req)
		if err != nil {
			return fmt.Errorf("failed to make request(#%d) to polygon API: %w", i+1, err)
		}

		dec := json.NewDecoder(res.Body)

		var r Response[[]OptionsContract]
		if err = dec.Decode(&r); err != nil {
			return fmt.Errorf("failed to decode JSON response(#%d) from polygon API: %w", i+1, err)
		} else if r.ErrorMessage != "" {
			return fmt.Errorf("error from polygon API(#%d): %s", i+1, r.ErrorMessage)
		}

		for _, contract := range r.Results {
			_, opt, err := options.FromString(contract.Ticker)
			if err != nil {
				return fmt.Errorf("failed to parse ticker from polygon API request #%d: %w", i+1, err)
			}
			select {
			case ch <- opt:
				j++
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		if r.NextURL == "" {
			break
		} else {
			url = fmt.Sprintf("%s&apiKey=%s", r.NextURL, c.Key) // clown face
		}
	}

	return nil
}

// w - you should be able to just say "5*time.Minute" for 5-minute candles, if dsc(descending) true, data is reversed
// context, channel, ticker, option contract type(call/put), strike(& peak) expiration range, start & dur(expiration range duration), sort attribute, descending, limit
// optionals:
func Tickers(c *Client, ctx context.Context, ch chan Ticker, attr options.Sort, dsc bool, limit int, prefix string) error {
	// An underlying or deliverable associated with an option contract.
	type Underlying struct {
		Amount     float64 `json:"amount,omitempty"`
		Type       string  `json:"type,omitempty"`
		Underlying string  `json:"underlying,omitempty"`
	}

	values := url.Values{}

	values.Set("apiKey", c.Key)
	values.Set("active", "true")

	if attr != options.None {
		values.Set("sort", attr.String())
	}

	if dsc {
		values.Set("order", "dsc")
	} else {
		values.Set("order", "asc")
	}

	if prefix != "" {
		values.Set("ticker.gte", prefix)
		p2 := []byte(prefix)

		for i := len(p2); i > 0; i-- {
			if p2[i-1] == 'Z' {
				p2 = p2[:len(p2)-1]
			} else {
				p2[i-1] = p2[i-1] + 1
				break
			}
		}
		values.Set("ticker.lt", string(p2))
	}

	if limit > 0 {
		values.Set("limit", strconv.Itoa(limit))
	}

	// api.polygon.io/v3/reference/options/contracts/?underlying_ticker=SPY&contract_type=call&strike_price=436&expired=true&&apiKey=iYg_vHnH8uqb4SpOetyQDtOYUoVVGTcW
	url := fmt.Sprintf("https://api.polygon.io/v3/reference/tickers?%s", values.Encode())

	for i, j := 0, 0; ; i++ {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}

		res, err := c.Http.Do(req)
		if err != nil {
			return fmt.Errorf("failed to make request(#%d) to polygon API: %w", i+1, err)
		}

		dec := json.NewDecoder(res.Body)

		var r Response[[]Ticker]
		if err = dec.Decode(&r); err != nil {
			return fmt.Errorf("failed to decode JSON response(#%d) from polygon API: %w", i+1, err)
		} else if r.ErrorMessage != "" {
			return fmt.Errorf("error from polygon API(#%d): %s", i+1, r.ErrorMessage)
		}

		for _, ticker := range r.Results {
			select {
			case ch <- ticker:
				j++
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		if r.NextURL == "" {
			break
		} else {
			url = fmt.Sprintf("%s&apiKey=%s", r.NextURL, c.Key) // clown face
		}
	}

	return nil
}
