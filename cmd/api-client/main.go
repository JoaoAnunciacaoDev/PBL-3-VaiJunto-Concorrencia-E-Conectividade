package main

import (
	"bufio"
	"flag"
	"log"
	"os"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/client"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
)

// main é o ponto de entrada do aplicativo cliente. Ele inicia a interface de terminal para interação com o usuário.
func main() {
	defaultAddr := "localhost:8080"
	if envAddr := os.Getenv("VAIJUNTO_SERVER_ADDR"); envAddr != "" {
		defaultAddr = envAddr
	}

	defaultWallets := os.Getenv("VAIJUNTO_WALLETS_DIR")
	if defaultWallets == "" {
		defaultWallets = client.DefaultWalletsDir()
	}

	address := flag.String("addr", defaultAddr, "endereço TCP do servidor no formato host:porta")
	walletsDir := flag.String("wallets-dir", defaultWallets, "diretório local para armazenamento das carteiras ECDSA")
	flag.Parse()

	err := client.RunTerminal(
		*address,
		bufio.NewReader(os.Stdin),
		os.Stdout,
		client.TerminalOptions{
			Title:              "VaiJunto",
			DefaultRole:        models.RolePassenger,
			AllowRoleSelection: true,
			WalletsDir:         *walletsDir,
		},
	)

	if err != nil {
		log.Fatal(err)
	}
}
