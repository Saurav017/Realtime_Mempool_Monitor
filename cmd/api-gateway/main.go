package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"realtime-mempool-monitor/internal/config"
	grpcserver "realtime-mempool-monitor/internal/grpc"
	"realtime-mempool-monitor/internal/storage"
)

func main() {
	cfg := config.Load()
	storage.Connect(cfg)

	// Start gRPC
	go grpcserver.StartGRPCServer()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	http.HandleFunc("/tx/latest", func(w http.ResponseWriter, r *http.Request) {
		limitStr := r.URL.Query().Get("limit")
		if limitStr == "" {
			limitStr = "20"
		}

		limit, _ := strconv.Atoi(limitStr)

		txs, err := storage.GetLatestTXs(limit)
		if err != nil {
			http.Error(w, "Failed to fetch txs", 500)
			return
		}

		json.NewEncoder(w).Encode(txs)
	})

	log.Println("🌐 API Gateway running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
