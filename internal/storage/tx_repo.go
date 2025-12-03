package storage

import (
	"context"
	"log"
)

func SaveTX(hash, from, to, gas string) {
	_, err := DB.Exec(context.Background(),
		`
		INSERT INTO transactions (hash, from_address, to_address, gas_price)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (hash) DO NOTHING
		`,
		hash, from, to, gas,
	)

	if err != nil {
		log.Println("❌ Failed to save TX:", err)
	}
}
