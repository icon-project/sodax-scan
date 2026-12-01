package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sync"
	"time"
)

const (
	tickerURL = "https://api.coingecko.com/api/v3/coins/markets?vs_currency=usd" +
		"&ids=binancecoin,ethereum,bitcoin,injective-protocol,avalanche-2,arbitrum,optimism,polygon-ecosystem-token,sui,stellar,solana,sonic-3,hyperliquid,kaia" +
		"&order=market_cap_desc&per_page=100&page=1&sparkline=false"
	tickerTTL   = 10 * time.Minute
	tickerRetry = time.Minute
)

type TickerItem struct {
	Symbol string
	Image  string
	Price  string
	Up     bool
	Change string
}

type coingeckoAsset struct {
	Name      string   `json:"name"`
	Symbol    string   `json:"symbol"`
	Image     string   `json:"image"`
	Price     *float64 `json:"current_price"`
	Change24h *float64 `json:"price_change_percentage_24h"`
}

type Ticker struct {
	mu         sync.Mutex
	items      []TickerItem
	nextFetch  time.Time
	refreshing bool
	client     *http.Client
	url        string
}

func newTicker() *Ticker {
	return &Ticker{client: &http.Client{Timeout: 4 * time.Second}, url: tickerURL}
}

func (t *Ticker) Items() []TickerItem {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.refreshing && time.Now().After(t.nextFetch) {
		t.refreshing = true
		go t.refresh()
	}
	return t.items
}

func (t *Ticker) refresh() {
	items, err := t.fetch()
	t.mu.Lock()
	defer t.mu.Unlock()
	t.refreshing = false
	if err != nil {
		log.Printf("ticker: %v", err)
		t.nextFetch = time.Now().Add(tickerRetry)
		return
	}
	t.items = items
	t.nextFetch = time.Now().Add(tickerTTL)
}

func (t *Ticker) fetch() ([]TickerItem, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	res, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	var assets []coingeckoAsset
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20)).Decode(&assets); err != nil {
		return nil, err
	}
	return tickerItems(assets), nil
}

func tickerItems(assets []coingeckoAsset) []TickerItem {
	var out []TickerItem
	for _, a := range assets {
		if a.Price == nil {
			continue
		}
		change := 0.0
		if a.Change24h != nil {
			change = *a.Change24h
		}
		out = append(out, TickerItem{
			Symbol: a.Symbol,
			Image:  a.Image,
			Price:  fmt.Sprintf("$%.2f", *a.Price),
			Up:     change > 0,
			Change: fmt.Sprintf("%.2f%%", math.Abs(change)),
		})
	}
	return out
}
