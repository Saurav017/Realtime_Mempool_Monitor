package eth

import (
	"context"
	"encoding/json"
	"log"

	"realtime-mempool-monitor/internal/redis"

	"github.com/ethereum/go-ethereum/core/types"
)

type MempoolListener struct {
	client   *EthereumClient
	producer *redis.RedisProducer
}

func NewMempoolListener(client *EthereumClient, producer *redis.RedisProducer) *MempoolListener {
	return &MempoolListener{client: client, producer: producer}
}

func (m *MempoolListener) Start(ctx context.Context) error {
	log.Println("📡 Subscribing to pending Ethereum transactions...")

	headerChan := make(chan *types.Header)

	sub, err := m.client.Client.SubscribeNewHead(ctx, headerChan)
	if err != nil {
		return err
	}

	txChan := make(chan *types.Transaction)
	go func() {
		for header := range headerChan {
			// Fetch transactions for the new block header
			block, err := m.client.Client.BlockByHash(ctx, header.Hash())
			if err != nil {
				log.Println("❌ Error fetching block:", err)
				continue
			}
			for _, tx := range block.Transactions() {
				txChan <- tx
			}
		}
	}()

	log.Println("🚀 Mempool listener started!")

	for {
		select {
		case err := <-sub.Err():
			log.Println("❌ Subscription error:", err)
			return err

		case tx := <-txChan:
			// Convert to JSON for pipeline
			raw, _ := json.Marshal(tx)
			m.producer.Push(raw)
		}
	}
}
