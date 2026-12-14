package main

import (
	"context"
	"errors"
	"log"
	"sync/atomic"
	"time"
)

var errBusy = errors.New("database busy, try again shortly")

type dbGate struct {
	all   chan struct{}
	heavy chan struct{}
	wait  time.Duration
	shed  atomic.Int64
}

func newDBGate(slots, heavySlots int, wait time.Duration) *dbGate {
	return &dbGate{
		all:   make(chan struct{}, slots),
		heavy: make(chan struct{}, heavySlots),
		wait:  wait,
	}
}

func (g *dbGate) enter(ctx context.Context, heavy bool) (func(), error) {
	timer := time.NewTimer(g.wait)
	defer timer.Stop()
	if heavy {
		if err := g.take(ctx, timer, g.heavy); err != nil {
			return nil, err
		}
	}
	if err := g.take(ctx, timer, g.all); err != nil {
		if heavy {
			<-g.heavy
		}
		return nil, err
	}
	return func() {
		<-g.all
		if heavy {
			<-g.heavy
		}
	}, nil
}

func (g *dbGate) take(ctx context.Context, timer *time.Timer, slots chan struct{}) error {
	select {
	case slots <- struct{}{}:
		return nil
	case <-timer.C:
		g.shed.Add(1)
		return errBusy
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (g *dbGate) reportShed(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if n := g.shed.Swap(0); n > 0 {
				log.Printf("db gate: shed %d requests in the last %s", n, every)
			}
		}
	}
}
