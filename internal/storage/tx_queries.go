package storage

import (
	"context"
)

type TxRecord struct {
	Hash     string `json:"hash"`
	From     string `json:"from"`
	To       string `json:"to"`
	GasPrice string `json:"gasPrice"`
	Time     string `json:"time"`
}

func GetLatestTXs(limit int) ([]TxRecord, error) {
	rows, err := DB.Query(context.Background(),
		`SELECT hash, from_address, to_address, gas_price, time
		 FROM transactions
		 ORDER BY time DESC
		 LIMIT $1`, limit)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []TxRecord

	for rows.Next() {
		var r TxRecord
		rows.Scan(&r.Hash, &r.From, &r.To, &r.GasPrice, &r.Time)
		results = append(results, r)
	}

	return results, nil
}
