package client

import (
	"context"
	"log"

	"github.com/ethereum/go-ethereum/ethclient"
)

func NewEthClient(rpcURL string) *ethclient.Client {
	client, err := ethclient.DialContext(context.Background(), rpcURL)
	if err != nil {
		log.Fatalf("Error connecting to the RPC url: %v", err)
	}
	return client
}
