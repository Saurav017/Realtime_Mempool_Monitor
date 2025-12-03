package analyzer

import "log"

type WalletActivity struct {
	counts map[string]int
}

func (w *WalletActivity) Track(tx map[string]interface{}) {
	if w.counts == nil {
		w.counts = make(map[string]int)
	}

	from := tx["from"].(string)
	w.counts[from]++

	if w.counts[from]%20 == 0 { // every 20 txs
		log.Println("👤 Active wallet detected:", from, "→", w.counts[from], "txs")
	}
}
