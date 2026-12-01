package main

import (
	"sort"
	"strings"
)

type NetworkInfo struct {
	Key         string
	Name        string
	Logo        string
	NativeAsset string
	Nid         string
}

var networkOrder = []string{
	"avax", "sui", "near", "sonic", "icon", "injective", "stellar", "solana", "stacks", "base",
	"arbitrum", "polygon", "optimism", "bsc", "nibiru", "hyperliquid", "lightlink", "ethereum",
	"redbelly", "kaia", "bitcoin", "aleo", "hedera", "robinhood", "monad", "xrp", "zcash", "ton", "tron", "cardano",
}

var nativeAssets = map[string]string{
	"avax": "AVAX", "sui": "SUI", "near": "NEAR", "sonic": "Sonic", "icon": "ICX", "injective": "INJ",
	"stellar": "XLM", "solana": "SOL", "stacks": "STX", "base": "ETH", "arbitrum": "ETH", "polygon": "POL",
	"optimism": "ETH", "bsc": "ETH", "nibiru": "NIBI", "hyperliquid": "HYPE", "lightlink": "ETH",
	"ethereum": "ETH", "redbelly": "RBNT", "kaia": "KAIA", "bitcoin": "BTC", "aleo": "ALEO", "hedera": "HBAR",
	"robinhood": "ETH", "monad": "MON", "xrp": "XRP", "zcash": "ZEC", "ton": "TON", "tron": "TRX", "cardano": "ADA",
}

var networkDisplayNames = map[string]string{
	"avax": "Avalanche", "sui": "Sui", "near": "NEAR", "sonic": "Sonic", "icon": "ICON", "injective": "Injective",
	"stellar": "Stellar", "solana": "Solana", "stacks": "Stacks", "base": "Base", "arbitrum": "Arbitrum",
	"polygon": "Polygon", "optimism": "Optimism", "bsc": "BNB Chain", "nibiru": "Nibiru", "hyperliquid": "HyperEVM",
	"lightlink": "LightLink", "ethereum": "Ethereum", "redbelly": "Redbelly", "kaia": "Kaia", "bitcoin": "Bitcoin",
	"aleo": "Aleo", "hedera": "Hedera", "robinhood": "Robinhood Chain", "monad": "Monad", "xrp": "XRP Ledger",
	"zcash": "Zcash", "ton": "TON", "tron": "TRON", "cardano": "Cardano",
}

var chainModes = map[string]string{
	"monad": "sweep", "zcash": "sweep",
	"ton": "memo", "tron": "memo", "xrp": "memo", "cardano": "memo",
}

var bareHashNetworks = map[string]bool{"66": true, "1815": true}

var msgActionTypes = []string{
	"SendMsg", "Transfer", "Borrow", "Supply", "Deposit", "Withdraw", "CreateIntent", "CancelIntent",
	"IntentFilled", "Migration", "Reverted", "SolverMarketPlaceFill",
}

var statusFilters = []string{"pending", "attested", "delivered", "executed", "failed", "rollbacked"}

type Option struct{ Value, Label string }

var messageKinds = []Option{
	{"relay", "Relay"}, {"mpc", "MPC"}, {"hub", "Hub only"}, {"solver", "SolverMarketPlaceFill"},
}

type Networks struct {
	list   []NetworkInfo
	byNid  map[string]string
	nidFor map[string]string
}

func newNetworks(nids map[string]string) *Networks {
	n := &Networks{byNid: map[string]string{}, nidFor: map[string]string{}}
	keys := append([]string{}, networkOrder...)
	for k := range nids {
		if _, known := nativeAssets[k]; !known {
			keys = append(keys, k)
		}
	}
	sort.SliceStable(keys[len(networkOrder):], func(i, j int) bool {
		return keys[len(networkOrder)+i] < keys[len(networkOrder)+j]
	})
	for _, k := range keys {
		nid, ok := nids[k]
		if !ok {
			continue
		}
		logo := "/images/network-" + k + ".png"
		if k == "hedera" {
			logo = "/images/network-hedera.svg"
		}
		n.list = append(n.list, NetworkInfo{Key: k, Name: displayName(k), Logo: logo, NativeAsset: nativeAssets[k], Nid: nid})
		n.byNid[nid] = k
		n.nidFor[k] = nid
	}
	return n
}

func displayName(key string) string {
	if d, ok := networkDisplayNames[strings.ToLower(key)]; ok {
		return d
	}
	return key
}

func (n *Networks) KeyOf(nid string) string { return n.byNid[nid] }

func (n *Networks) NidOf(key string) string { return n.nidFor[key] }

func (n *Networks) ChainMode(nid string) string { return chainModes[n.byNid[nid]] }

func (n *Networks) List() []NetworkInfo { return n.list }
