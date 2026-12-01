package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

//go:embed configs/*.json
var configFS embed.FS

type Config struct {
	Addr         string
	Mainnet      bool
	AllowOrigins []string
	Networks     map[string]string
	TxURLs       map[string]string
}

func loadConfig() (Config, error) {
	cfg := Config{
		Addr:    ":" + envOr("PORT", "4000"),
		Mainnet: os.Getenv("USE_MAINNET") == "true",
	}

	file := "configs/testnet_deployment.json"
	if cfg.Mainnet {
		file = "configs/mainnet_deployment.json"
	}
	raw, err := configFS.ReadFile(file)
	if err != nil {
		return cfg, err
	}
	var deployment struct {
		Networks map[string]struct {
			Nid json.Number `json:"nid"`
		} `json:"networks"`
	}
	if err := json.Unmarshal(raw, &deployment); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", file, err)
	}
	cfg.Networks = make(map[string]string, len(deployment.Networks))
	for name, n := range deployment.Networks {
		cfg.Networks[name] = n.Nid.String()
	}

	cfg.TxURLs = make(map[string]string)
	for name, urls := range explorerTxURLs {
		nid, ok := cfg.Networks[name]
		if !ok {
			continue
		}
		if cfg.Mainnet {
			cfg.TxURLs[nid] = urls[0]
		} else {
			cfg.TxURLs[nid] = urls[1]
		}
	}

	cfg.AllowOrigins = append([]string{}, defaultAllowedOrigins...)
	if extra := os.Getenv("ALLOW_ORIGINS"); extra != "" {
		cfg.AllowOrigins = append(cfg.AllowOrigins, strings.Split(extra, ";")...)
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

var defaultAllowedOrigins = []string{
	"http://localhost:3000",
	"http://localhost:80",
	"http://localhost",
	"http://localhost:3100",
	"http://3.95.20.254:3100",
	"http://3.95.20.254:3000",
	"http://18.220.104.29:80",
	"http://xcall-scan.nw.iconblockchain.xyz",
	"https://xcall-scan.nw.iconblockchain.xyz",
	"http://icongmp-mainnet.icon.community",
	"https://icongmp-mainnet.icon.community",
	"http://testnet.xcallscan.xyz",
	"https://testnet.xcallscan.xyz",
	"http://xcallscan.xyz",
	"https://xcallscan.xyz",
	"https://balanced-network-interface-([a-zA-Z0-9]*)-balanced-dao.vercel.app(.*)",
	"https://sodaxscan.com",
	"https://testnet.sodaxscan.com",
}

var explorerTxURLs = map[string][2]string{
	"bsc":         {"https://bscscan.com/tx/", "https://testnet.bscscan.com/tx/"},
	"icon":        {"https://tracker.icon.community/transaction/", "https://tracker.lisbon.icon.community/transaction/"},
	"avax":        {"https://snowtrace.io/tx/", "https://testnet.snowtrace.io/tx/"},
	"base":        {"https://basescan.org/tx/", "https://sepolia.basescan.org/tx/"},
	"arbitrum":    {"https://arbiscan.io/tx/", "https://sepolia.arbiscan.io/tx/"},
	"optimism":    {"https://optimistic.etherscan.io/tx/", "https://sepolia-optimism.etherscan.io/tx/"},
	"sui":         {"https://suivision.xyz/txblock/", "https://testnet.suivision.xyz/txblock/"},
	"polygon":     {"https://polygonscan.com/tx/", "https://amoy.polygonscan.com/tx/"},
	"stellar":     {"https://stellar.expert/explorer/public/tx/", "https://stellar.expert/explorer/testnet/tx/"},
	"solana":      {"https://solscan.io/tx/{txHash}", "https://solscan.io/tx/{txHash}?cluster=devnet"},
	"near":        {"https://nearblocks.io/txns/", "https://testnet.nearblocks.io/txns/"},
	"sonic":       {"https://sonicscan.org/tx/", "https://testnet.sonicscan.org/tx/"},
	"injective":   {"https://explorer.injective.network/transaction/", "https://testnet.explorer.injective.network/transaction/"},
	"stacks":      {"https://explorer.hiro.so/txid/", "https://explorer.hiro.so/txid/"},
	"nibiru":      {"https://nibiscan.io/tx/", "https://testnet.nibiscan.io/tx/"},
	"hyperliquid": {"https://hyperevmscan.io/tx/", "https://hyperevmscan.io/tx/"},
	"lightlink":   {"https://phoenix.lightlink.io/tx/", "https://phoenix.lightlink.io/tx/"},
	"ethereum":    {"https://etherscan.io/tx/", "https://etherscan.io/tx/"},
	"redbelly":    {"https://redbelly.routescan.io/tx/", "https://redbelly.routescan.io/tx/"},
	"kaia":        {"https://kaiascan.io/tx/", "https://kaiascan.io/tx/"},
	"bitcoin":     {"https://ordiscan.com/tx/", "https://uniscan.cc/signet/tx/"},
	"aleo":        {"https://explorer.provable.com/transaction/", "https://testnet.explorer.provable.com/transaction/"},
	"hedera":      {"https://hashscan.io/mainnet/transaction/", "https://hashscan.io/testnet/transaction/"},
	"robinhood":   {"https://robinhoodchain.blockscout.com/tx/", "https://robinhoodchain.blockscout.com/tx/"},
	"monad":       {"https://monadscan.com/tx/", "https://monadscan.com/tx/"},
	"xrp":         {"https://xrpscan.com/tx/", "https://xrpscan.com/tx/"},
	"zcash":       {"https://mainnet.zcashexplorer.app/transactions/", "https://mainnet.zcashexplorer.app/transactions/"},
	"ton":         {"https://tonviewer.com/transaction/", "https://tonviewer.com/transaction/"},
	"tron":        {"https://tronscan.org/#/transaction/", "https://tronscan.org/#/transaction/"},
	"cardano":     {"https://cardanoscan.io/transaction/", "https://cardanoscan.io/transaction/"},
}
