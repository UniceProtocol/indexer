package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/insizaki/indexer/internal/client"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	rpcURL := os.Getenv("RPC_URL")

	if rpcURL == "" {
		log.Fatalf("RPC_URL not set in .env file")
	}

	ethclient := client.NewEthClient(rpcURL)
	defer ethclient.Close()

	header, err := ethclient.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatalf("Error getting block by number: %v", err)
	}

	fmt.Printf("Connected to latest block number: %s\n", header.Number.String())

	fmt.Println("blockNumber ", header.Number)
	fmt.Println("parentHash ", header.ParentHash)
	fmt.Println("unclesHash ", header.UncleHash)
	fmt.Println("stateHash ", header.TxHash)
	fmt.Println("receiptsHash ", header.ReceiptHash)
	fmt.Println("difficulty ", header.Difficulty)
	fmt.Println("gasLimit ", header.GasLimit)
	fmt.Println("gasUsed ", header.GasUsed)
	fmt.Println("timestamp ", header.Time)
	fmt.Println("extra ", header.Extra)
	fmt.Println("mixDigest ", header.MixDigest)
	fmt.Println("nonce ", header.Nonce)
}
