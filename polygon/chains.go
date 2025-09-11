package polygon

import (
	"context"
	"fmt"
	"github.com/google/btree"
	"polygon/aggregates"
	"polygon/options"
	"sort"
	"strings"
	"time"
	"log"
)

func keys[K comparable, V any](m map[K]V) []K {
	i := len(m)
	arr := make([]K, i)
	for k := range m {
		i--
		arr[i] = k
	}
	return arr
}

type Chain map[options.Option]aggregates.Aggregate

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
	log.Println("chains:", symbol, start, dur )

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
	var p peaker
	i := 1


	go func() {
		for p.option = range opts {
			p.ch = make(chan struct {
				time.Time
				aggregates.Aggregate
			}, 1000)
			p.aggregate = aggregates.Aggregate{}
			p.time = time.Time{}
			tree.ReplaceOrInsert(p)
			go func(p peaker, i int) {
				ticker := p.option.Ticker(symbol)
				if err := Aggregates(c, ctx, p.ch, ticker, width, start, dur, false, false, 1000); err != nil {
					cancel(fmt.Errorf("could not fetch aggregates for ticker %s: %w", ticker, err))
				}
				close(p.ch)
			}(p, i)
			i++
			log.Println("HERE", i)
		}
	}()

	if err := Options(c, ctx, opts, symbol, 0, 0, 0, start, start.Add(dur), options.ExpirationDate, false, 100); err != nil {
		cancel(fmt.Errorf("failed to fetch options: %w", err))
	}

	close(opts)

	log.Println("HERE")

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

	for tree.Len() > 0 {
		p, _ = tree.DeleteMin()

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
					tree.ReplaceOrInsert(p)
				}
			}
		case <-ctx.Done():
			return fmt.Errorf("gathering aggregates: %w", context.Cause(ctx))
		}
	}

	return nil
}
