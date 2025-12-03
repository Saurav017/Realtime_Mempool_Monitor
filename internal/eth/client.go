package eth

import (
	"fmt"

	"github.com/ethereum/go-ethereum/ethclient"
)

type EthereumClient struct {
	Client *ethclient.Client
}

func NewEthereumClient(wsURL string) (*EthereumClient, error) {
	client, err := ethclient.Dial(wsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %w", err)
	}
	return &EthereumClient{Client: client}, nil
}
