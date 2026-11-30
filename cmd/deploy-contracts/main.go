package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
)

func main() {
	rpcURL := flag.String("rpc", "http://localhost:8545", "URL JSON-RPC do nó Besu")
	keyFile := flag.String("key-file", "blockchain/nodes/node-a/key", "chave privada do deployer")
	chainID := flag.Int64("chain-id", chain.DefaultChainID, "Chain ID da rede Besu")
	outPath := flag.String("out", "blockchain/contracts.json", "arquivo JSON de saída com endereços")
	flag.Parse()

	deployer, err := chain.LoadWalletFromFile(*keyFile)
	if err != nil {
		log.Fatalf("Erro ao carregar chave do deployer: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("Implantando contratos na rede %s (deployer=%s)...\n", *rpcURL, deployer.Address.Hex())
	addrs, err := chain.DeployAll(ctx, *rpcURL, deployer, *chainID)
	if err != nil {
		log.Fatalf("Erro no deploy dos contratos: %v", err)
	}

	if err := chain.SaveAddresses(*outPath, addrs); err != nil {
		log.Fatalf("Erro ao salvar endereços: %v", err)
	}

	fmt.Printf("Contratos implantados e salvos em %s:\n", *outPath)
	fmt.Printf("  Token      : %s\n", addrs.Token)
	fmt.Printf("  Identity   : %s\n", addrs.Identity)
	fmt.Printf("  Reputation : %s\n", addrs.Reputation)
	fmt.Printf("  Escrow     : %s\n", addrs.Escrow)
}
