package main

// ticker -> contract type -> expiration date -> strike price

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	filepath "path"
	"polygon"
	"polygon/aggregates"
	"polygon/currency"
	"polygon/options"
	"strconv"
	"strings"
	"time"
)

func Options(c *polygon.Client, ctx context.Context, ch chan options.Option, ticker string, kind options.Type, strike, peak int, start, end time.Time, attr options.Sort, dsc bool, limit int) error {

	// An underlying or deliverable associated with an option contract.
	type Underlying struct {
		Amount float64 `json:"amount,omitempty"`
		Type   string  `json:"type,omitempty"`
		Name   string  `json:"underlying,omitempty"`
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

		var r polygon.Response[[]OptionsContract]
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
func Tickers(c *polygon.Client, ctx context.Context, ch chan polygon.Ticker, attr options.Sort, dsc bool, limit int, prefix string) error {
	// An underlying or deliverable associated with an option contract.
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
		fmt.Println("gte:", prefix, "le", string(p2))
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

		var r polygon.Response[[]polygon.Ticker]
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

type PrefixReader struct {
	prefix string
	line   string
	r      *bufio.Scanner
}

func NewPrefixReader(r io.Reader, prefix string) *PrefixReader {
	return &PrefixReader{
		r:      bufio.NewScanner(r),
		prefix: prefix,
	}
}

func (r *PrefixReader) Read(buf []byte) (n int, err error) {
	for len(buf) > 0 {
		if len(r.line) != 0 {
			m := copy(buf, r.line)
			buf = buf[m:]
			r.line = r.line[m:]
			n += m
			continue
		} else if !r.r.Scan() {
			err = io.EOF
			return
		} else {
			r.line = r.r.Text() + "\n"
		}

		if len(r.prefix) == 0 || strings.HasPrefix(r.line, r.prefix) {
		} else {
			r.line = ""
		}
	}

	err = r.r.Err()
	return
}

func Listen(ctx context.Context, ch chan net.Conn, listener net.Listener) {
	defer close(ch)
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("error accepting connection:", err)
			continue
		}
		select {
		case ch <- conn:
		case <-ctx.Done():
			return
		}
	}
}

var (
	ServeDirectory string
)

func ServeHTTP(ctx context.Context, client *polygon.Client) {
	var (
		err      error
		listener net.Listener
		conns    chan net.Conn = make(chan net.Conn)
		config                 = &tls.Config{
			Certificates: make([]tls.Certificate, 1),
		}
	)

	if s := os.Getenv("SERVE_DIR"); s != "" {
		ServeDirectory = s
	} else {
		ServeDirectory = "public"
	}

	log.Println("SERVEDIR", ServeDirectory)

	config.Certificates[0], err = tls.LoadX509KeyPair("/etc/letsencrypt/live/isreal.estate/fullchain.pem",
		"/etc/letsencrypt/live/isreal.estate/privkey.pem")

	if err != nil {
		log.Println("failed to load certificates:", err)
	} else if listener, err := tls.Listen("tcp", ":8443", config); err != nil {
		log.Println("error starting HTTPS listener:", err)
	} else {
		go Listen(ctx, conns, listener)
		log.Printf("listening on %s\n", listener.Addr().String())
	}

	if listener, err = net.Listen("tcp", ":8080"); err != nil {
		log.Fatalln("error starting HTTP listener:", err)
	} else {
		go Listen(ctx, conns, listener)
		log.Printf("listening on %s\n", listener.Addr().String())
	}

	// load balancer - connection times out quicker the more connections there are
	const (
		total   = 256
		timeout = 30 * time.Minute
	)

	var (
		tokens    = make(chan struct{})
		durations = make(chan time.Duration)
	)

	go func() {
		n := total
		for {
			// timeout*(total/n)
			// or
			// (timeout*total) / (timeout*n)
			d := (time.Duration(n+1) * timeout) / (time.Duration(total + 1))
			if n > 0 {
				select {
				case tokens <- struct{}{}:
					n--
				case <-tokens:
					n++
				case durations <- d:
				case <-ctx.Done():
					return
				}
			} else {
				select {
				case <-tokens:
					n++
				case durations <- d:
				case <-ctx.Done():
					return
				}
			}

		}
	}()

	for conn := range conns {
		select {
		case <-tokens:
			// borrow token
		case <-ctx.Done():
			return
		}
		go func(conn net.Conn) {
			defer conn.Close()

			t := time.Now().Add(<-durations)
			conn.SetReadDeadline(t)

			reader := bufio.NewReader(conn)

			if req, err := http.ReadRequest(reader); err != nil {
				log.Println("error reading request:", err)
			} else {
				ctx, cancel := context.WithDeadline(ctx, t)
				defer cancel()

				res := http.Response{
					Proto:      "HTTP/1.1",
					ProtoMajor: 1,
					ProtoMinor: 1,
				}

				res.StatusCode, res.Header, res.Body = handle(ctx, req, conn, client)
				if err != nil {
					log.Println("error processing request:", err)
				}

				res.Status = http.StatusText(res.StatusCode)

				log.Printf("%-24s %7s %-24s - %d(%s)\n", conn.RemoteAddr().String(), req.Method, req.URL.Path, res.StatusCode, res.Status)
				if err = res.Write(conn); err != nil {
					log.Println("error writing request:", err)
					return
				}
			}

			select {
			case tokens <- struct{}{}:
				// return token
			case <-ctx.Done():
				return
			}
		}(conn)
	}
}

func handle(ctx context.Context, req *http.Request, conn net.Conn, client *polygon.Client) (code int, header http.Header, r io.ReadCloser) {
	code = http.StatusOK

	if strings.HasPrefix(req.URL.Path, "/contracts/") {
	}

	var path string
	if p := strings.Split(req.URL.Path, "/"); len(p) > 1 {
		path = p[1]
	}

	switch path {
	case "":
		code = http.StatusMovedPermanently
		header = http.Header{
			"Location": []string{"/dashboard/"},
		}
		return

	case "tickers":
		log.Println("tickers!")
		tickers := make(chan polygon.Ticker)
		go func() {
			err := Tickers(client, ctx, tickers, 0, false, 0, "")
			if err != nil {
				log.Println("Tickers error:", err)
			}
			close(tickers)
		}()

		var w io.WriteCloser
		r, w = io.Pipe()

		go func() {
			for t := range tickers {
				if len(t.Ticker) >= 2 && t.Ticker[1] == ':' {
					log.Println("continuing")
					continue
				}
				fmt.Fprintf(w, "%s\n", t.Ticker)
			}
		}()

		return
	case "contracts":
		ticker := req.URL.Path[len("/contracts/"):]
		if len(ticker) < 0 {
			return http.StatusBadRequest, nil, nil
		}

		ch := make(chan options.Option)
		go func() {
			err := Options(client, ctx, ch, ticker, options.Any, 0, 0, time.Time{}, time.Now().Add(time.Hour*24*14), options.ExpirationDate, false, 10)
			if err != nil {
				log.Println("fetch tickers error:", err)
			}
			close(ch)
		}()

		opts := make([]options.Option, 0)
		for result := range ch {
			log.Println(result)
			opts = append(opts, result)
		}

		buf, err := json.Marshal(opts)
		if err != nil {
			return http.StatusInternalServerError, nil, nil
		}

		r = io.NopCloser(bytes.NewReader(buf))
		return
	case "chains":
		key := req.URL.Path[len("/chains/"):]
		keys := strings.Split(key, "/")
		if len(keys) < 3 {
			return http.StatusBadRequest, nil, nil
		}

		ticker := keys[0]
		start, err := time.Parse("2006-01-02", keys[1])
		if err != nil {
			log.Println("parsing date", err)
			return http.StatusBadRequest, nil, nil
		}

		end, err := time.Parse("2006-01-02", keys[2])
		if err != nil {
			log.Println("parsing date", err)
			return http.StatusBadRequest, nil, nil
		}

		ch := make(chan struct {
			time.Time
			polygon.Chain
		})

		go func() {
			err := polygon.Chains(client, ctx, ch, ticker, options.Any, 0, 0, start, end.Sub(start), time.Hour*24, options.StrikePrice, false, 10)
			if err != nil {
				log.Println("fetch tickers error:", err)
			}
			close(ch)
		}()

		m := make(map[time.Time]map[currency.USD]aggregates.Aggregate)
		ts := make(map[options.Option]time.Time)
		for r := range ch {
			for opt, agg := range r.Chain {
				log.Println(r.Time)
				if _, ok := m[opt.Expiration]; !ok {
					m[opt.Expiration] = make(map[currency.USD]aggregates.Aggregate)
				} else if t, ok := ts[opt]; ok && t.Before(r.Time) {
					log.Println("skipping", opt.Expiration, opt.Strike, "with", r.Time)
					continue
				}
				m[opt.Expiration][opt.Strike] = agg
				ts[opt] = r.Time

			}
		}

		buf, err := json.Marshal(m)
		if err != nil {
			log.Println("MARSHAL ERROR:", err)
			return http.StatusInternalServerError, nil, nil
		}

		r = io.NopCloser(bytes.NewReader(buf))
		return
	default:
		if req.Method != "GET" {
			return http.StatusNotFound, nil, nil
		}

		path := filepath.Join(ServeDirectory, filepath.Clean(req.URL.Path))

		if strings.HasSuffix(req.URL.Path, "/") {
			path = filepath.Join(ServeDirectory, filepath.Clean(req.URL.Path), "index.html")
		}

		info, err := os.Stat(path)
		if err != nil {
			return http.StatusNotFound, nil, nil
		} else if info.IsDir() {
			code = http.StatusMovedPermanently
			header = http.Header{
				"Location": []string{req.URL.Path + "/"},
			}
			return
		} else if ts := req.Header.Get("If-Modified-Since"); ts == "" {
			// fine
		} else if t, err := time.Parse(http.TimeFormat, ts); err != nil {
			// fine
			log.Printf("If-Modified-Since time parse failure: %v\n", err)
		} else if !info.ModTime().Truncate(time.Second).After(t) {
			return http.StatusNotModified, nil, nil
		}

		if r, err = os.Open(path); err != nil {
			log.Println("error openning:", err)
			return http.StatusInternalServerError, nil, nil
		}

		header = http.Header{
			"Content-Type":   []string{mime.TypeByExtension(filepath.Ext(path))},
			"Last-Modified":  []string{info.ModTime().UTC().Format(http.TimeFormat)},
			"Content-Length": []string{strconv.FormatInt(info.Size(), 10)},
		}
	}
	return
}

func main() {
	ctx, _ := context.WithCancelCause(context.Background())
	client := &http.Client{
		Timeout:   0,
		Transport: NewTransport(ctx, 8),
	}

	c := polygon.NewClient(client, "D9dcvpW0vw8CG72xsBal42pGTK66lSE9")

	ServeHTTP(ctx, c)
}
