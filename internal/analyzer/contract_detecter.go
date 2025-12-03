package analyzer

import "log"

type ContractDetector struct{}

func (c *ContractDetector) Check(tx map[string]interface{}) bool {
	_, exists := tx["to"]
	if !exists {
		return false
	}

	// contract interaction detection logic
	inputData, ok := tx["input"].(string)
	if ok && len(inputData) > 10 {
		log.Println("📘 Contract call with data:", inputData[:10], "...")
		return true
	}

	return false
}
