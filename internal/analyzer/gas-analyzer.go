package analyzer

import (
	"log"
	"math/big"
)

type GasAnalyzer struct{}

func (g *GasAnalyzer) Check(tx map[string]interface{}) bool {
	gasPriceField := tx["gasPrice"]
	if gasPriceField == nil {
		return false
	}

	gasPrice := new(big.Int)
	gasPrice.SetString(gasPriceField.(string), 10)

	threshold := big.NewInt(80_000_000_000) // 80 gwei

	if gasPrice.Cmp(threshold) > 0 {
		log.Println("⚠️ Gas spike:", gasPrice.String())
		return true
	}

	return false
}
