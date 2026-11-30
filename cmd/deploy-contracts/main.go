package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	rpcURL := flag.String("rpc", "http://localhost:8545", "URL JSON-RPC do nó Besu")
	keyFile := flag.String("key-file", "blockchain/nodes/node-a/key", "chave privada do deployer")
	chainID := flag.Int64("chain-id", chain.DefaultChainID, "Chain ID da rede Besu")
	outPath := flag.String("out", "blockchain/contracts.json", "arquivo JSON de saída com endereços")
	skipIfExists := flag.Bool("skip-if-exists", false, "pula redeploy se o arquivo existir e houver código on-chain")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if *skipIfExists {
		if existing, err := chain.LoadAddresses(*outPath); err == nil {
			if eth, dErr := ethclient.DialContext(ctx, *rpcURL); dErr == nil {
				code, cErr := eth.CodeAt(ctx, existing.EscrowAddr(), nil)
				eth.Close()
				if cErr == nil && len(code) > 0 {
					fmt.Printf("Contratos já implantados e ativos em %s (Escrow=%s); pulando redeploy.\n", *outPath, existing.Escrow)
					return
				}
			}
		}
	}

	deployer, err := chain.LoadWalletFromFile(*keyFile)
	if err != nil {
		log.Fatalf("Erro ao carregar chave do deployer: %v", err)
	}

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
