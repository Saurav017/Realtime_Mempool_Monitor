package analyzer

import (
	"encoding/json"
	"fmt"
	"realtime-mempool-monitor/internal/storage"
	"realtime-mempool-monitor/internal/ws"
)

type Engine struct {
	Gas       *GasAnalyzer
	Contracts *ContractDetector
	Wallets   *WalletActivity
	WS        *ws.Hub
}

func NewEngine(hub *ws.Hub) *Engine {
	return &Engine{
		Gas:       &GasAnalyzer{},
		Contracts: &ContractDetector{},
		Wallets:   &WalletActivity{},
		WS:        hub,
	}
}

func (e *Engine) Process(tx map[string]interface{}) {
	// Convert required fields
	hash := tx["hash"].(string)
	from := tx["from"].(string)

	var to string
	if tx["to"] != nil {
		to = tx["to"].(string)
	} else {
		to = ""
	}

	gas := ""
	if tx["gasPrice"] != nil {
		gas = tx["gasPrice"].(string)
	}

	// Save in DB
	storage.SaveTX(hash, from, to, gas)

	// Broadcast to WebSocket
	jsonBytes, _ := json.Marshal(tx)
	e.WS.Broadcast <- jsonBytes

	// Also print
	fmt.Println("💾 Saved & Broadcast TX:", hash)
}
