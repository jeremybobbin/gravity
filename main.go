package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mickey"
	"mime"
	"net"
	"net/http"
	"os"
	filepath "path"
	"polygon"
	"polygon/currency"
	"polygon/options"
	"polygon/orders"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	GetTickers chan io.Reader = make(chan io.Reader)
)

func FetchTickers(ctx context.Context, client *polygon.Client) {
	defer close(GetTickers)

	var (
		ok     bool
		r      io.Reader
		ch     chan io.Reader
		muxer  *mickey.Muxer
		muxers = make(chan *mickey.Muxer)
	)

	go func() {
		defer close(muxers)

		for t := time.NewTicker(24 * time.Hour); ; <-t.C {
			tickers := make(chan polygon.Ticker)
			go func() {
				defer close(tickers)

				err := polygon.Tickers(client, ctx, tickers, 0, false, 0, "")
				if err != nil {
					log.Println("Tickers error:", err)
				}
			}()

			var (
				w io.WriteCloser
				r io.ReadCloser
			)
			r, w = io.Pipe()

			go func() {
				defer w.Close()

				for t := range tickers {
					if len(t.Ticker) >= 2 && t.Ticker[1] == ':' {
						continue
					}
					fmt.Fprintf(w, "%s\n", t.Ticker)
				}
			}()

			select {
			case muxers <- mickey.New(r):
			case <-ctx.Done():
				return
			}
		}
	}()

	for {

		select {
		case ch <- r:
			r = muxer.NewReader()
		case muxer, ok = <-muxers:
			if !ok {
				return
			}
			if r == nil {
				r = muxer.NewReader()
			}
			ch = GetTickers
		}
	}

}

func GetMap(ctx context.Context, client *polygon.Client, ticker string, day time.Time) (map[currency.USD][4]orders.Order, error) {
	calls := make(chan polygon.ChainsType)
	puts := make(chan polygon.ChainsType)

	m := make(map[currency.USD][4]orders.Order)

	var (
		ok    bool
		slice [4]orders.Order
		err   error
	)

	go func() {
		defer close(puts)

		err = polygon.Chains(client, ctx, puts, ticker, options.Put, day, 0, false, 1000)
		if err != nil {
			log.Println("fetch chains error:", err)
		}
	}()

	for r := range puts {
		slice = m[r.USD]

		for i := 0; i < 2; i++ {
			if r.Orders[i].Size != 0 && r.Orders[i].Price != 0 {
				slice[i] = r.Orders[i]
			}
		}
		m[r.USD] = slice
	}

	if err != nil {
		return nil, err
	}

	go func() {
		defer close(calls)

		err = polygon.Chains(client, ctx, calls, ticker, options.Call, day, 0, false, 1000)
		if err != nil {
			log.Println("fetch chains error:", err)
		}
	}()

	for r := range calls {
		if slice, ok = m[r.USD]; !ok {
			m[r.USD] = slice
		}

		for i := 0; i < 2; i++ {
			if r.Orders[i].Size != 0 && r.Orders[i].Price != 0 {
				slice[i+2] = r.Orders[i]
			}
		}
		m[r.USD] = slice
	}

	return m, err
}

type TickerDate struct {
	string
	time.Time
}

type ChainResult struct {
	buf []byte
	err error
}

var (
	Lock   = &sync.Mutex{}
	Chains = make(map[TickerDate]chan ChainResult)
)

func handle(ctx context.Context, req *http.Request, conn net.Conn, client *polygon.Client) (code int, header http.Header, r io.ReadCloser) {
	code = http.StatusOK

	var path string
	if p := strings.Split(req.URL.Path, "/"); len(p) > 1 {
		path = p[1]
	}

	switch path {
	case "tickers":
		r = io.NopCloser(<-GetTickers)
		return
	case "expirations":
		key := req.URL.Path[len("/expirations/"):]
		keys := strings.Split(key, "/")
		if len(keys) < 1 {
			return http.StatusBadRequest, nil, nil
		}

		var contract options.Type

		ticker := keys[0]

		ch := make(chan options.Option)
		go func() {
			t := time.Now()
			err := polygon.Options(client, ctx, ch, ticker, contract, 0, 0, t.Add(-time.Hour*24*28), t.Add(time.Hour*24*28), options.Expiration, false, 1000)
			if err != nil {
				log.Println("fetch options error:", err)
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
		path := req.URL.Path[len("/chains/"):]
		keys := strings.Split(path, "/")
		if len(keys) < 2 {
			return http.StatusBadRequest, nil, nil
		}

		ticker := keys[0]

		day, err := time.Parse("2006-01-02", keys[1])
		if err != nil {
			log.Println("parsing date", err)
			return http.StatusBadRequest, nil, nil
		}

		key := TickerDate{
			string: ticker,
			Time:   day,
		}

		Lock.Lock()
		ch, ok := Chains[key]

	repeat:

		if !ok {
			log.Println(key.string, key.Time)

			ch = make(chan ChainResult)
			Chains[key] = ch

			go func() {
				defer close(ch)

				ctx, _ := context.WithTimeout(context.Background(), time.Minute*10)

				m, err := GetMap(ctx, client, ticker, day)
				if err != nil {
					log.Println("error marshalling aggregation:")
					return
				}

				var result ChainResult
				result.buf, result.err = json.Marshal(m)
				if result.err != nil {
					log.Println("error marshalling aggregation:", err)
					return
				}

				for {
					select {
					case <-ctx.Done():
						return
					case ch <- result:
					}
				}
			}()
		}

		result, ok := <-ch

		if !ok {
			goto repeat
		}

		Lock.Unlock()

		if result.err != nil {
			log.Println("chains error:", err)
			return http.StatusInternalServerError, nil, nil
		}

		header = http.Header{
			"Content-Type": []string{"application/json"},
		}

		r = io.NopCloser(bytes.NewReader(result.buf))

		return
	case "nbbo":
		key := req.URL.Path[len("/nbbo/"):]
		keys := strings.Split(key, "/")
		if len(keys) < 1 {
			return http.StatusBadRequest, nil, nil
		}

		ticker := keys[0]

		nbbo, err := polygon.NBBO(client, ctx, ticker)
		if err != nil {
			log.Println("fetch aggregates error:", err)
			return http.StatusInternalServerError, nil, nil
		}

		buf, err := json.Marshal(nbbo)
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
		Transport: NewTransport(ctx, 32),
	}

	c := polygon.NewClient(client, "D9dcvpW0vw8CG72xsBal42pGTK66lSE9")

	go FetchTickers(ctx, c)

	ServeHTTP(ctx, c, handle)
}
