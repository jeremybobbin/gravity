package polygon

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/btree"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"polygon/aggregates"
	"polygon/currency"
	"polygon/options"
	"polygon/orders"
	"polygon/quotes"
	"sort"
	"strconv"
	"strings"
	"sync"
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

type offer struct {
	AskPrice float64 `json:"P",omitempty`
	AskSize  int     `json:"S",omitempty`
	//Ticker   string  `json:"T",omitempty`
	Exchange int     `json:"X",omitempty`
	BidPrice float64 `json:"p",omitempty`
	Sequence int     `json:"q",omitempty`
	BidSize  int     `json:"s",omitempty`
	//Timestamp int64     `json:"t"`
	Exchange1 int   `json:"x"`
	Timestamp int64 `json:"y"`
	Tape      int   `json:"z"`
}

type Chain map[options.Option]aggregates.Aggregate

type quote struct {
	AskExchange     int     `json:"ask_exchange"`
	AskPrice        float64 `json:"ask_price"`
	AskSize         int     `json:"ask_size"`
	BidExchange     int     `json:"bid_exchange"`
	BidPrice        float64 `json:"bid_price"`
	BidSize         int     `json:"bid_size"`
	Conditions      []int   `json:"conditions"`
	ParticipantTime int64   `json:"participant_timestamp"`
	SequenceNumber  int     `json:"sequence_number"`
	SIPTime         int64   `json:"sip_timestamp"`
}

type aggregate struct {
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

type contract struct {
	AdditionalUnderlyings []underlying `json:"additional_underlyings,omitempty"`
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

type underlying struct {
	Amount     float64 `json:"amount,omitempty"`
	Type       string  `json:"type,omitempty"`
	Underlying string  `json:"underlying,omitempty"`
}

func (c Chain) MarshalJSON() ([]byte, error) {
	m := make(map[string]aggregates.Aggregate, len(c))
	for k, v := range c {
		m[k.Ticker("")] = v
	}
	return json.Marshal(m)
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

func NBBO(c *Client, ctx context.Context, symbol string) (pair [2]orders.Order, err error) {
	// Polygon.io API aggregate
	values := url.Values{}

	values.Set("apiKey", c.Key)

	url := fmt.Sprintf("https://api.polygon.io/v2/last/nbbo/%s?%s",
		symbol,
		values.Encode())

	var (
		req *http.Request
		res *http.Response
	)

	req, err = http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return
	}

	res, err = c.Http.Do(req)
	if err != nil {
		return
	}

	dec := json.NewDecoder(io.TeeReader(res.Body, os.Stderr))

	var r Response[offer]
	err = dec.Decode(&r)

	return [2]orders.Order{
		orders.Order{
			Price: currency.USDFromFloat(r.Results.AskPrice),
			Size:  r.Results.AskSize,
		},
		orders.Order{
			Price: currency.USDFromFloat(r.Results.BidPrice),
			Size:  r.Results.BidSize,
		},
	}, err
}

func Quotes(c *Client, ctx context.Context, bids, asks chan quotes.Quote, symbol string, t time.Time, dsc bool, limit int) error {
	// Polygon.io API aggregate
	values := url.Values{}

	values.Set("apiKey", c.Key)

	if dsc {
		values.Set("sort", "dsc")
	} else {
		values.Set("sort", "asc")
	}

	if limit > 0 {
		values.Set("limit", strconv.Itoa(limit))
	}

	if t.IsZero() {
	} else {
		values.Set("expiration_date", t.Format("2006-01-02"))
	}

	url := fmt.Sprintf("https://api.polygon.io/v3/quotes/%s?%s",
		symbol,
		values.Encode())

	var i, j int
	for i, j = 0, 0; ; i++ {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}

		res, err := c.Http.Do(req)
		if err != nil {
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

		var e quote
		for dec.More() {
			err = dec.Decode(&e)
			if err != nil {
				return fmt.Errorf("failed to decode aggregate(#%d) from request(#%d) from polygon API: %w", i+1, j+1, err)
			}

			var (
				ch chan quotes.Quote
				q  quotes.Quote
			)

			if e.AskExchange != 0 {
				ch = asks
				q = quotes.Quote{
					Exchange: e.AskExchange,
					Size:     e.AskSize,
					Price:    currency.USDFromFloat(e.AskPrice),
					Time:     time.Unix(0, e.SIPTime),
				}
			} else {
				ch = bids
				q = quotes.Quote{
					Exchange: e.BidExchange,
					Size:     e.BidSize,
					Price:    currency.USDFromFloat(e.BidPrice),
					Time:     time.Unix(0, e.SIPTime),
				}
			}

			log.Println(q.Time.String(), q.Price, q.Size)

			select {
			case ch <- q:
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
// context, channel, ticker, candle width, time window start, time window duration, adjusted, descending, limit
func Aggregates(c *Client, ctx context.Context, ch chan struct {
	time.Time
	aggregates.Aggregate
}, symbol string, w time.Duration, start time.Time, dur time.Duration, adj, dsc bool, limit int) error {
	// Polygon.io API aggregate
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

	var i, j int
	for i, j = 0, 0; ; i++ {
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

		var agg aggregate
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
		values.Set("expiration_date", start.Format("2006-01-02"))
		values.Set("expiration_date.gte", start.Format("2006-01-02"))
	} else {
		values.Set("expiration_date.lte", end.Format("2006-01-02"))
	}

	if limit > 0 {
		values.Set("limit", strconv.Itoa(limit))
	}

	// api.polygon.io/v3/reference/options/contracts/?underlying_ticker=SPY&contract_type=call&strike_price=436&expired=true&&apiKey=iYg_vHnH8uqb4SpOetyQDtOYUoVVGTcW
	url := fmt.Sprintf("https://api.polygon.io/v3/reference/options/contracts?%s", values.Encode())
	log.Println("URL", url)

	for i, j := 0, 0; ; i++ {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}

		req.Header.Set("Accept-Encoding", "gzip")

		res, err := c.Http.Do(req)
		if err != nil {
			return fmt.Errorf("failed to make request(#%d) to polygon API: %w", i+1, err)
		}

		gunzip, err := gzip.NewReader(res.Body)
		if err != nil {
			return fmt.Errorf("failed to decompress response(#%d) from polygon API: %w", i+1, err)
		}
		dec := json.NewDecoder(gunzip)

		var r Response[[]contract]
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
	type Underlying struct {
		Amount     float64 `json:"amount,omitempty"`
		Type       string  `json:"type,omitempty"`
		Underlying string  `json:"underlying,omitempty"`
	}

	values := url.Values{}

	values.Set("apiKey", c.Key)
	values.Set("active", "true")
	values.Set("market", "stocks")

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

	url := fmt.Sprintf("https://api.polygon.io/v3/reference/tickers?%s", values.Encode())

	for i, j := 0, 0; ; i++ {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}

		req.Header.Set("Accept-Encoding", "gzip")

		res, err := c.Http.Do(req)
		if err != nil {
			return fmt.Errorf("failed to make request(#%d) to polygon API: %w", i+1, err)
		}

		gunzip, err := gzip.NewReader(res.Body)
		if err != nil {
			return fmt.Errorf("failed to decompress response(#%d) from polygon API: %w", i+1, err)
		}
		dec := json.NewDecoder(gunzip)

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

func keys[K comparable, V any](m map[K]V) []K {
	i := len(m)
	arr := make([]K, i)
	for k := range m {
		i--
		arr[i] = k
	}
	return arr
}

func (c Chain) String() string {
	opts := keys(c)
	sort.Slice(opts, func(a, b int) bool {
		if opts[a].Expiration != opts[b].Expiration {
			return opts[a].Expiration.Before(opts[b].Expiration)
		} else if opts[a].Type != opts[b].Type {
			return opts[a].Type < opts[b].Type
		} else if opts[a].Strike != opts[b].Strike {
			return opts[a].Strike < opts[b].Strike
		} else {
			return c[opts[a]].Close < c[opts[b]].Close
		}
	})

	var b strings.Builder
	for i := range opts {
		if i == 0 || opts[i-1].Expiration != opts[i].Expiration {
			fmt.Fprintf(&b, "\texpiring %v\n", opts[i].Expiration)
		}
		if i == 0 || opts[i-1].Type != opts[i].Type {
			fmt.Fprintf(&b, "\t\t%v\n", opts[i].Type)
		}
		fmt.Fprintf(&b, "\t\t\t%v: %6v\n", opts[i].Strike, c[opts[i]].Close)
	}
	return b.String()
}

func Chains(c *Client, ctx context.Context, chains chan struct {
	time.Time
	Chain
}, symbol string, kind options.Type, strike, peak int, start time.Time, dur, width time.Duration, attr options.Sort, dsc bool, limit int) error {

	type peaker struct {
		option    options.Option
		time      time.Time
		aggregate aggregates.Aggregate
		ch        chan struct {
			time.Time
			aggregates.Aggregate
		}
	}

	compare := func(l, m peaker) bool {
		if t1, t2 := l.time, m.time; t1 != t2 {
			return t1.Before(t2)
		}

		// compare over-arching option
		if l.option.Expiration != m.option.Expiration {
			return l.option.Expiration.Before(m.option.Expiration)
		} else if l.option.Type != m.option.Type {
			return l.option.Type < m.option.Type
		} else {
			return l.option.Strike < m.option.Strike
		}
	}

	ctx, cancel := context.WithCancelCause(ctx)

	opts := make(chan options.Option)

	tree := btree.NewG(2, compare)
	i := 1

	lock := &sync.Mutex{}

	N := 512
	go func() {
		var p peaker
		for p.option = range opts {
			p.ch = make(chan struct {
				time.Time
				aggregates.Aggregate
			}, N)
			p.aggregate = aggregates.Aggregate{}
			p.time = time.Time{}
			lock.Lock()
			tree.ReplaceOrInsert(p)
			lock.Unlock()
			go func(p peaker, i int) {
				ticker := p.option.Ticker(symbol)
				e := time.Unix(0, 0)
				if err := Aggregates(c, ctx, p.ch, ticker, width, e, time.Now().Sub(e), false, false, N); err != nil {
					cancel(fmt.Errorf("could not fetch aggregates for ticker %s: %w", ticker, err))
				}
				close(p.ch)
			}(p, i)
			i++
		}
	}()

	if err := Options(c, ctx, opts, symbol, 0, 0, 0, start, start.Add(dur), options.Expiration, false, 100); err != nil {
		cancel(fmt.Errorf("failed to fetch options: %w", err))
	}

	close(opts)

	log.Println("FINISHED WITH OPTIONS")

	// since we're out of the "opts" loop, we know opts is closed, which means err was set.
	if err := context.Cause(ctx); err != nil {
		return err
	}

	var t time.Time
	var chain Chain

	var e struct {
		time.Time
		aggregates.Aggregate
	}
	var ok bool

	for {
		lock.Lock()
		if tree.Len() <= 0 {
			break
		}
		p, _ := tree.DeleteMin()
		lock.Unlock()

		// send the chain along if either
		// - all aggregates are now later than what's in the current chain
		// - there are no other aggregates left
		if chain != nil && len(chain) > 0 && !t.IsZero() && p.time != t {
			select {
			case chains <- struct {
				time.Time
				Chain
			}{
				t,
				chain,
			}:
				chain = nil
			case <-ctx.Done():
				return fmt.Errorf("sending chain: %w", context.Cause(ctx))
			}
		}

		if !p.time.IsZero() { // if time is initialized in the peaker struct
			if chain == nil {
				t = p.time
				chain = make(map[options.Option]aggregates.Aggregate)
			}

			chain[p.option] = p.aggregate
		}

		select {
		case e, ok = <-p.ch:
			{
				if ok {
					p.aggregate = e.Aggregate
					p.time = e.Time
					lock.Lock()
					tree.ReplaceOrInsert(p)
					lock.Unlock()
				}
			}
		case <-ctx.Done():
			return fmt.Errorf("gathering aggregates: %w", context.Cause(ctx))
		}
	}

	return nil
}

type Chains2Type struct {
	USD currency.USD
	Orders [2]orders.Order
}

func Chains2(c *Client, ctx context.Context, ch chan Chains2Type, symbol string, kind options.Type, start time.Time, attr options.Sort, dsc bool, limit int) error {
	ctx, cancel := context.WithCancelCause(ctx)

	opts := make(chan options.Option)

	go func() {
		if err := Options(c, ctx, opts, symbol, 0, 0, 0, start, start.Add(time.Hour*24), options.Strike, false, 100); err != nil {
			cancel(fmt.Errorf("failed to fetch options: %w", err))
		}

		close(opts)
	}()

	wg := &sync.WaitGroup{}

	for o := range opts {
		wg.Add(1)
		go func(o options.Option) {
			defer wg.Done()
			nbbo, err := NBBO(c, ctx, o.Ticker(symbol))
			if err != nil {
				cancel(fmt.Errorf("could not fetch aggregates for ticker %s: %w", o.Ticker(symbol), err))
			}
			e := Chains2Type{
				USD: o.Strike,
				Orders: nbbo,
			}

			select {
			case ch<-e:
			case <-ctx.Done():
			}
		}(o)
	}

	wg.Wait()
	// since we're out of the "opts" loop, we know opts is closed, which means err was set.
	if err := context.Cause(ctx); err != nil {
		return err
	}

	return nil
}

