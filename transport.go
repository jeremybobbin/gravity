package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
)

type result struct {
	res *http.Response
	err error
}

type job struct {
	request *http.Request
	results chan result
}

type Transport struct {
	jobs chan job
	ctx  context.Context
}

func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	j := job{
		request: r,
		results: make(chan result),
	}

	select {
	case <-t.ctx.Done():
		return nil, t.ctx.Err()
	case t.jobs <- j:
	}

	select {
	case <-t.ctx.Done():
		return nil, t.ctx.Err()
	case r := <-j.results:
		return r.res, r.err
	}
}

func NewTransport(ctx context.Context, n int) *Transport {
	jobs := make(chan job, n)

	t := &Transport{
		ctx:  ctx,
		jobs: jobs,
	}

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var r result
			client := &http.Client{}
			for j := range jobs {
				r.res, r.err = client.Do(j.request.WithContext(ctx))

				path := strings.Split(j.request.URL.String(), "/")
				if len(path) > 6 {
					if true {
						// no-op
					} else if strings.HasPrefix(path[6], "O") {
						if file, err := os.Create(path[6]); err != nil {
							panic(err)
						} else {
							r.res.Body = io.NopCloser(io.TeeReader(r.res.Body, file))
						}
					} else if strings.HasPrefix(path[6], "contracts") {
						name := "cursor"
						if cursor := j.request.URL.Query()["cursor"]; len(cursor) > 0 {
							name = cursor[0][0:10]
						}
						if file, err := os.Create(name); err != nil {
							panic(err)
						} else {
							r.res.Body = io.NopCloser(io.TeeReader(r.res.Body, file))
						}

					}
				}

				select {
				case <-t.ctx.Done():
					return
				case j.results <- r:
				}
				close(j.results)
			}
		}(i)
	}

	go func() {
		wg.Wait()
		close(jobs)
	}()

	return t
}
