package main

import (
	"context"
	"log"

	"realtime-mempool-monitor/internal/config"
	"realtime-mempool-monitor/internal/eth"
	"realtime-mempool-monitor/internal/redis"
)

func main() {
	log.Println("🚀 Listener Service Starting...")

	cfg := config.Load()

	ethClient, err := eth.NewEthereumClient(cfg.AlchemyWS)
	if err != nil {
		log.Fatalf("❌ Ethereum connection failed: %v", err)
	}

	producer := redis.NewRedisProducer(cfg)
	listener := eth.NewMempoolListener(ethClient, producer)

	log.Println("📡 Connected to Ethereum. Listening for mempool transactions...")

	err = listener.Start(context.Background())
	if err != nil {
		log.Fatalf("❌ Listener crashed: %v", err)
	}
}
