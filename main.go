package main

import (
	_ "github.com/jeremybobbin/money/polygon"
	"bufio"
	"context"
	"crypto/tls"
	_ "encoding/json"
	_ "fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	filepath "path"
	"strconv"
	"strings"
	"time"
)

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
	Tickers []string
)

func ServeHTTP(ctx context.Context) {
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
		timeout = 60 * time.Second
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
				res.StatusCode, res.Header, res.Body = handle(ctx, req, conn)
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

func handle(ctx context.Context, req *http.Request, conn net.Conn) (code int, header http.Header, r io.ReadCloser) {
	code = http.StatusOK

	switch req.URL.Path {
	case "", "/":
		code = http.StatusMovedPermanently
		header = http.Header{
			"Location": []string{"/dashboard/"},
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
	/*
	client := &http.Client{
		//Transport: NewTransport(ctx, 12),
	}
	*/

	/*
	c := polygon.NewClient(client, "iYg_vHnH8uqb4SpOetyQDtOYUoVVGTcW")
	ch := make(chan polygon.TickerInfo)

	go func() {
		defer close(ch)
		//err := polygon.Chains(c, ctx, ch, symbol, 0, 0, 0, date, dur, 1*time.Minute, 0, false, 100)
		err := polygon.Tickers(c, ctx, ch, 0, false, 100)
		fmt.Println("err:", err)
	}()

	for t := range ch {
		fmt.Printf("%s\n", t.Ticker)
		Tickers = append(Tickers, t.Ticker)
	}
	fmt.Printf("\n")
	*/

	ServeHTTP(ctx)
}
