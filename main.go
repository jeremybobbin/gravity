package main

import (
	"bytes"
	"compress/gzip"
	"context"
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

func Tickers(c *polygon.Client, ctx context.Context, ch chan polygon.Ticker, attr options.Sort, dsc bool, limit int, prefix string) error {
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

func handle(ctx context.Context, req *http.Request, conn net.Conn, client *polygon.Client) (code int, header http.Header, r io.ReadCloser) {
	code = http.StatusOK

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
	case "expirations":
		key := req.URL.Path[len("/expirations/"):]
		keys := strings.Split(key, "/")
		if len(keys) < 2 {
			return http.StatusBadRequest, nil, nil
		}

		var contract options.Type

		switch keys[0] {
		case "put":
			contract = options.Put
		case "call":
			contract = options.Call
		case "any":
			contract = options.Any
		default:
			return http.StatusBadRequest, nil, nil
		}

		ticker := keys[1]

		ch := make(chan options.Option)
		go func() {
			t := time.Now()
			err := polygon.Options(client, ctx, ch, ticker, contract, 0, 0, t.Add(-time.Hour*24*7), t.Add(time.Hour*24*14), options.Expiration, false, 10)
			if err != nil {
				log.Println("fetch tickers error:", err)
			}
			close(ch)
		}()

		expirations := make(map[time.Time]struct{})
		for result := range ch {
			expirations[result.Expiration] = struct{}{}
		}

		buf, err := json.Marshal(expirations)
		if err != nil {
			log.Println("error marshalling aggregation:", err)
			return http.StatusInternalServerError, nil, nil
		}

		r = io.NopCloser(bytes.NewReader(buf))
		header = http.Header{
			"Content-Type": []string{"application/json"},
		}
		return
	case "chains":
		key := req.URL.Path[len("/chains/"):]
		keys := strings.Split(key, "/")
		if len(keys) < 3 {
			return http.StatusBadRequest, nil, nil
		}

		var contract options.Type

		switch keys[0] {
		case "put":
			contract = options.Put
		case "call":
			contract = options.Call
		default:
			return http.StatusBadRequest, nil, nil
		}

		ticker := keys[1]
		day, err := time.Parse("2006-01-02", keys[2])
		if err != nil {
			log.Println("parsing date", err)
			return http.StatusBadRequest, nil, nil
		}

		ch := make(chan struct {
			time.Time
			polygon.Chain
		})

		go func() {
			err := polygon.Chains(client, ctx, ch, ticker, contract, 0, 0, day, time.Hour*24, time.Hour*24, options.Strike, false, 10)
			if err != nil {
				log.Println("fetch tickers error:", err)
			}
			close(ch)
		}()

		m := make(map[currency.USD]aggregates.Aggregate)
		for r := range ch {
			for opt, agg := range r.Chain {
				m[opt.Strike] = agg
			}
		}

		buf, err := json.Marshal(m)
		if err != nil {
			log.Println("error marshalling aggregation:", err)
			return http.StatusInternalServerError, nil, nil
		}

		r = io.NopCloser(bytes.NewReader(buf))
		header = http.Header{
			"Content-Type": []string{"application/json"},
		}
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
		Transport: NewTransport(ctx, 16),
	}

	c := polygon.NewClient(client, "D9dcvpW0vw8CG72xsBal42pGTK66lSE9")

	ServeHTTP(ctx, c)
}
