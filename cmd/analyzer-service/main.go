package main

import (
	"log"

	"realtime-mempool-monitor/internal/analyzer"
	"realtime-mempool-monitor/internal/config"
	"realtime-mempool-monitor/internal/redis"
	"realtime-mempool-monitor/internal/storage"
	"realtime-mempool-monitor/internal/ws"
)

func main() {
	log.Println("🚀 Analyzer Service Starting...")

	cfg := config.Load()

	// Connect DB
	storage.Connect(cfg)

	// Setup WebSocket Hub (optional until connected to WS service)
	hub := ws.NewHub()
	go hub.Run()

	engine := analyzer.NewEngine(hub)

	consumer := redis.NewConsumer(cfg.RedisURL, cfg.RedisStream)

	log.Println("📡 Analyzer subscribed to Redis stream:", cfg.RedisStream)

	consumer.Start(engine)
}
