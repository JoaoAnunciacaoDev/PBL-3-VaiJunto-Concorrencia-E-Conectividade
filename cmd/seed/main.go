package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/client"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/enum"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/protocol"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

var (
	seedChainClient *chain.Client
	seedMinter      *chain.Wallet
	seedChainSet    = make(map[string]bool)
)

const (
	seedPassword = "12345678Abc#"
	dateLayout   = "02/01/2006"
)

type seedUser struct {
	name  string
	email string
	cpf   string
	role  models.UserRole
}

type serverTarget struct {
	companyID string
	address   string
}

func main() {
	address := flag.String("addr", "", "endereço do servidor TCP único (ex: localhost:8080)")
	serversFlag := flag.String("servers", "", "lista de servidores das empresas (ex: empresa-a=localhost:8080,empresa-b=localhost:8082,empresa-c=localhost:8084)")
	dateText := flag.String("date", "", "data das caronas (dd/mm/aaaa). Se vazio, popula automaticamente para HOJE e AMANHÃ")
	chainRPCFlag := flag.String("chain-rpc", os.Getenv("VAIJUNTO_CHAIN_RPC"), "URL JSON-RPC do nó Besu")
	contractsFileFlag := flag.String("contracts-file", os.Getenv("VAIJUNTO_CONTRACTS_FILE"), "caminho do arquivo contracts.json")
	minterKeyFlag := flag.String("minter-key-file", os.Getenv("VAIJUNTO_MINTER_KEY_FILE"), "chave privada do minter de tokens VJT")
	flag.Parse()

	if *chainRPCFlag != "" && *contractsFileFlag != "" {
		addrs, cErr := chain.LoadAddresses(*contractsFileFlag)
		if cErr != nil {
			log.Fatalf("Erro ao carregar contracts.json: %v", cErr)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		cc, dErr := chain.Dial(ctx, *chainRPCFlag, addrs)
		cancel()
		if dErr != nil {
			log.Fatalf("Erro ao conectar ao nó Besu no seed: %v", dErr)
		}
		seedChainClient = cc
		defer cc.Close()
		if *minterKeyFlag != "" {
			w, wErr := chain.LoadWalletFromFile(*minterKeyFlag)
			if wErr != nil {
				log.Fatalf("Erro ao carregar chave do minter: %v", wErr)
			}
			seedMinter = w
		}
	}

	var dates []time.Time
	if *dateText != "" {
		d, err := time.ParseInLocation(dateLayout, *dateText, time.Local)
		if err != nil {
			log.Fatalf("Data inválida: %v", err)
		}
		dates = append(dates, d)
	} else {
		// Por padrão, popula para HOJE e para AMANHÃ para que os testes funcionem sem depender do dia/hora!
		today := time.Now()
		tomorrow := today.AddDate(0, 0, 1)
		dates = append(dates, today, tomorrow)
	}

	targets := parseTargets(*address, *serversFlag)
	if len(targets) == 0 {
		targets = []serverTarget{{companyID: "empresa-a", address: "localhost:8080"}}
	}

	fmt.Printf("====================================================================\n")
	fmt.Printf(" INICIANDO POVOAMENTO DE DADOS DE TESTE (CONSORCIO VAIJUNTO)\n")
	fmt.Printf(" Senha padrao de todas as contas: %s\n", seedPassword)
	for _, d := range dates {
		fmt.Printf("   -> Caronas sendo criadas para a data: %s\n", d.Format(dateLayout))
	}
	fmt.Printf("====================================================================\n\n")

	var seedErrors int
	for _, d := range dates {
		if *serversFlag != "" || len(targets) > 1 {
			seedErrors += seedConsortium(targets, d)
		} else {
			seedErrors += seedSingleServer(targets[0].address, d)
		}
	}

	if seedErrors > 0 {
		fmt.Printf("\n[!] Povoamento finalizado com %d erro(s). Verifique conectividade/firewall (porta 8080) e logs acima.\n", seedErrors)
		os.Exit(1)
	}

	if seedChainClient != nil && seedMinter != nil && len(targets) >= 3 {
		if err := seedInitialOnChainRatings(); err != nil {
			fmt.Printf("  [!] Aviso ao semear avaliações iniciais na blockchain: %v\n", err)
		}
	}

	fmt.Println("\n====================================================================")
	fmt.Println(" ROTEIROS DE DEMONSTRACAO PREPARADOS:")
	fmt.Println(" 1. CARONAS CONCORRENTES (Mesmo trecho em empresas diferentes):")
	fmt.Println("    - Feira de Santana -> Salvador:")
	fmt.Println("      * Empresa A (Ana): R$ 35,00 (08:00)")
	fmt.Println("      * Empresa B (Bruno): R$ 30,00 (08:15)")
	fmt.Println("      * Empresa C (Carlos): R$ 25,00 (08:30)")
	fmt.Println("    -> Na busca, o passageiro verá as 3 empresas lado a lado!")
	fmt.Println()
	fmt.Println(" 2. TRECHOS COMPLEMENTARES (Itinerario 2PC entre 2 empresas):")
	fmt.Println("    - Salvador -> Lencois:")
	fmt.Println("      * Trecho 1: Salvador -> Feira de Santana (Empresa A)")
	fmt.Println("      * Trecho 2: Feira de Santana -> Lencois (Empresa B)")
	fmt.Println("    -> Dispara o 2PC entre Empresa A e Empresa B!")
	fmt.Println()
	fmt.Println(" 3. VIAGEM INTEGRADA TOTAL (Itinerario 2PC entre as 3 empresas):")
	fmt.Println("    - Salvador -> Vitoria da Conquista (via Lencois):")
	fmt.Println("      * Trecho 1: Salvador -> Feira de Santana (Empresa A)")
	fmt.Println("      * Trecho 2: Feira de Santana -> Lencois (Empresa B)")
	fmt.Println("      * Trecho 3: Lencois -> Vitoria da Conquista (Empresa C)")
	fmt.Println("    -> Dispara o 2PC triangular entre Empresa A, B e C!")
	fmt.Println("====================================================================")
}

func parseTargets(singleAddr, serversRaw string) []serverTarget {
	var targets []serverTarget

	if serversRaw != "" {
		parts := strings.Split(serversRaw, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			sub := strings.SplitN(part, "=", 2)
			if len(sub) == 2 {
				targets = append(targets, serverTarget{
					companyID: strings.TrimSpace(sub[0]),
					address:   strings.TrimSpace(sub[1]),
				})
			} else {
				targets = append(targets, serverTarget{
					companyID: fmt.Sprintf("servidor-%d", len(targets)+1),
					address:   sub[0],
				})
			}
		}
		return targets
	}

	if singleAddr != "" {
		parts := strings.Split(singleAddr, ",")
		for idx, addr := range parts {
			addr = strings.TrimSpace(addr)
			if addr != "" {
				compID := "empresa-a"
				switch idx {
				case 1:
					compID = "empresa-b"
				case 2:
					compID = "empresa-c"
				}
				targets = append(targets, serverTarget{
					companyID: compID,
					address:   addr,
				})
			}
		}
	}

	return targets
}

func seedConsortium(targets []serverTarget, date time.Time) int {
	errCount := 0
	for _, target := range targets {
		fmt.Printf("\n--- Populando %s em %s ---\n", target.companyID, target.address)

		switch target.companyID {
		case "empresa-a":
			errCount += seedEmpresaA(target.address, date)
		case "empresa-b":
			errCount += seedEmpresaB(target.address, date)
		case "empresa-c":
			errCount += seedEmpresaC(target.address, date)
		default:
			// Servidor genérico
			errCount += seedGeneric(target.address, target.companyID, date)
		}
	}
	return errCount
}

func reportSeedErr(label string, err error) int {
	if err == nil {
		return 0
	}
	fmt.Printf("  [!] ERRO (%s): %v\n", label, err)
	return 1
}

func seedEmpresaA(address string, date time.Time) int {
	errCount := 0
	errCount += reportSeedErr("empresa-a/alice", registerUser(address, "empresa-a", seedUser{name: "Alice Passageira", email: "alice@gmail.com", cpf: "11111111111", role: models.RolePassenger}))

	ana := seedUser{name: "Ana Motorista", email: "ana@empresa-a.com", cpf: "22222222222", role: models.RoleDriver}
	anaVeh := protocol.CreateVehicleRequest{Plate: "ANA-1A01", Model: "Corolla", Color: "Branco", SeatCapacity: 50}

	// Carona 1: Salvador -> Feira de Santana -> Alagoinhas (alimenta conexões para B e C)
	dep1 := time.Date(date.Year(), date.Month(), date.Day(), 7, 0, 0, 0, time.Local)
	arrFeira1 := dep1.Add(90 * time.Minute)
	depFeira1 := arrFeira1.Add(15 * time.Minute)
	arrAla1 := depFeira1.Add(60 * time.Minute)
	ride1 := protocol.CreateRideRequest{
		DepartureAt: dep1,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.Salvador, Destination: enum.FeiraDeSantana, DepartureAt: dep1, ArrivalAt: arrFeira1, PriceCents: 3500, AvailableSeats: 50},
			{Origin: enum.FeiraDeSantana, Destination: enum.Alagoinhas, DepartureAt: depFeira1, ArrivalAt: arrAla1, PriceCents: 2000, AvailableSeats: 50},
		},
	}
	errCount += reportSeedErr("empresa-a/ana-ride1", seedDriver(address, "empresa-a", ana, anaVeh, ride1))

	// Carona 2 (Concorrente direta Feira -> Salvador): R$ 35,00
	dep2 := time.Date(date.Year(), date.Month(), date.Day(), 8, 0, 0, 0, time.Local)
	arr2 := dep2.Add(90 * time.Minute)
	ride2 := protocol.CreateRideRequest{
		DepartureAt: dep2,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.FeiraDeSantana, Destination: enum.Salvador, DepartureAt: dep2, ArrivalAt: arr2, PriceCents: 3500, AvailableSeats: 50},
		},
	}
	errCount += reportSeedErr("empresa-a/ana-ride2", ensureRideOnAddress(address, ana, ride2))
	return errCount
}

func seedEmpresaB(address string, date time.Time) int {
	errCount := 0
	errCount += reportSeedErr("empresa-b/beto", registerUser(address, "empresa-b", seedUser{name: "Beto Passageiro", email: "beto@gmail.com", cpf: "33333333333", role: models.RolePassenger}))

	bruno := seedUser{name: "Bruno Motorista", email: "bruno@empresa-b.com", cpf: "44444444444", role: models.RoleDriver}
	brunoVeh := protocol.CreateVehicleRequest{Plate: "BRU-2B02", Model: "Civic", Color: "Prata", SeatCapacity: 50}

	// Carona 1: Feira de Santana -> Lençóis (conecta com a Carona 1 da Ana que chega às 08:30 em Feira!)
	dep1 := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, time.Local)
	arrLencois1 := dep1.Add(4 * time.Hour)
	ride1 := protocol.CreateRideRequest{
		DepartureAt: dep1,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.FeiraDeSantana, Destination: enum.Lencois, DepartureAt: dep1, ArrivalAt: arrLencois1, PriceCents: 6500, AvailableSeats: 50},
		},
	}
	errCount += reportSeedErr("empresa-b/bruno-ride1", seedDriver(address, "empresa-b", bruno, brunoVeh, ride1))

	// Carona 2 (Concorrente direta Feira -> Salvador): R$ 30,00 (mais barata que a Empresa A!)
	dep2 := time.Date(date.Year(), date.Month(), date.Day(), 8, 15, 0, 0, time.Local)
	arr2 := dep2.Add(90 * time.Minute)
	ride2 := protocol.CreateRideRequest{
		DepartureAt: dep2,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.FeiraDeSantana, Destination: enum.Salvador, DepartureAt: dep2, ArrivalAt: arr2, PriceCents: 3000, AvailableSeats: 50},
		},
	}
	errCount += reportSeedErr("empresa-b/bruno-ride2", ensureRideOnAddress(address, bruno, ride2))
	return errCount
}

func seedEmpresaC(address string, date time.Time) int {
	errCount := 0
	errCount += reportSeedErr("empresa-c/carla", registerUser(address, "empresa-c", seedUser{name: "Carla Passageira", email: "carla@gmail.com", cpf: "55555555555", role: models.RolePassenger}))

	carlos := seedUser{name: "Carlos Motorista", email: "carlos@empresa-c.com", cpf: "66666666666", role: models.RoleDriver}
	carlosVeh := protocol.CreateVehicleRequest{Plate: "CAR-3C03", Model: "Renegade", Color: "Preto", SeatCapacity: 50}

	// Carona 1: Lençóis -> Vitória da Conquista (conecta com a Carona do Bruno que chega às 13:00 em Lençóis!)
	dep1 := time.Date(date.Year(), date.Month(), date.Day(), 14, 0, 0, 0, time.Local)
	arrVitoria1 := dep1.Add(4 * time.Hour)
	ride1 := protocol.CreateRideRequest{
		DepartureAt: dep1,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.Lencois, Destination: enum.VitoriaDaConquista, DepartureAt: dep1, ArrivalAt: arrVitoria1, PriceCents: 5500, AvailableSeats: 50},
		},
	}
	errCount += reportSeedErr("empresa-c/carlos-ride1", seedDriver(address, "empresa-c", carlos, carlosVeh, ride1))

	// Carona 2 (Concorrente direta Feira -> Salvador): R$ 25,00 (a mais barata do consórcio!)
	dep2 := time.Date(date.Year(), date.Month(), date.Day(), 8, 30, 0, 0, time.Local)
	arr2 := dep2.Add(90 * time.Minute)
	ride2 := protocol.CreateRideRequest{
		DepartureAt: dep2,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.FeiraDeSantana, Destination: enum.Salvador, DepartureAt: dep2, ArrivalAt: arr2, PriceCents: 2500, AvailableSeats: 50},
		},
	}

	errCount += reportSeedErr("empresa-c/carlos-ride2", ensureRideOnAddress(address, carlos, ride2))

	// Carona 3 (Teste de ABORT): somente uma vaga disponível
	dep3 := time.Date(date.Year(), date.Month(), date.Day(), 10, 0, 0, 0, time.Local)
	arr3 := dep3.Add(90 * time.Minute)

	ride3 := protocol.CreateRideRequest{
		DepartureAt: dep3,
		Segments: []protocol.CreateStageRequest{
			{
				Origin:         enum.FeiraDeSantana,
				Destination:    enum.Salvador,
				DepartureAt:    dep3,
				ArrivalAt:      arr3,
				PriceCents:     2000,
				AvailableSeats: 1,
			},
		},
	}

	errCount += reportSeedErr("empresa-c/carlos-ride3", ensureRideOnAddress(address, carlos, ride3))
	return errCount
}

func seedGeneric(address, compID string, date time.Time) int {
	drv := seedUser{name: fmt.Sprintf("Motorista %s", compID), email: fmt.Sprintf("driver@%s.test", compID), role: models.RoleDriver}
	veh := protocol.CreateVehicleRequest{Plate: "GEN-9999", Model: "Sedan", Color: "Cinza", SeatCapacity: 50}
	dep := time.Date(date.Year(), date.Month(), date.Day(), 8, 0, 0, 0, time.Local)
	arr := dep.Add(2 * time.Hour)
	ride := protocol.CreateRideRequest{
		DepartureAt: dep,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.FeiraDeSantana, Destination: enum.Salvador, DepartureAt: dep, ArrivalAt: arr, PriceCents: 3000, AvailableSeats: 50},
		},
	}
	return reportSeedErr(compID+"/driver", seedDriver(address, compID, drv, veh, ride))
}

func seedSingleServer(address string, date time.Time) int {
	fmt.Printf("Populando servidor unico em %s...\n", address)
	errCount := 0
	drivers := []seedUser{
		{name: "Ana Motorista", email: "ana@gmail.com", cpf: "22222222222", role: models.RoleDriver},
		{name: "Bruno Motorista", email: "bruno@gmail.com", cpf: "44444444444", role: models.RoleDriver},
	}
	passengers := []seedUser{
		{name: "Alice Passageira", email: "alice@gmail.com", cpf: "11111111111", role: models.RolePassenger},
		{name: "Beto Passageiro", email: "beto@gmail.com", cpf: "33333333333", role: models.RolePassenger},
	}

	for _, p := range passengers {
		errCount += reportSeedErr("single/"+p.email, registerUser(address, "empresa-a", p))
	}

	errCount += reportSeedErr("single/ana", seedDriver(address, "empresa-a", drivers[0], protocol.CreateVehicleRequest{
		Plate: "ANA-2026", Model: "Hatch", Color: "Azul", SeatCapacity: 50,
	}, anaRide(date)))

	errCount += reportSeedErr("single/bruno", seedDriver(address, "empresa-a", drivers[1], protocol.CreateVehicleRequest{
		Plate: "BRU-2026", Model: "Sedan", Color: "Prata", SeatCapacity: 50,
	}, brunoRide(date)))
	return errCount
}

func dialWithRetry(address string) (*client.TCPClient, error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		c, err := client.Dial(address)
		if err == nil {
			return c, nil
		}
		lastErr = err
		if attempt < 3 {
			time.Sleep(time.Second)
		}
	}
	return nil, lastErr
}

func registerUser(address, defaultCompanyID string, user seedUser) error {
	tcpClient, err := dialWithRetry(address)
	if err != nil {
		return fmt.Errorf("conectar para cadastrar %s em %s: %w", user.email, address, err)
	}
	defer tcpClient.Close()

	identityKey := strings.TrimSpace(user.cpf)
	if identityKey == "" {
		identityKey = strings.ToLower(strings.TrimSpace(user.email))
	}

	walletAddr := ""
	idHashHex := ""
	w, wErr := chain.DeterministicWallet(identityKey)
	if wErr == nil {
		walletAddr = w.Address.Hex()
		idHashHex = fmt.Sprintf("0x%x", chain.IdentityHash(identityKey))
	}

	response, err := send(tcpClient, protocol.ActionRegisterUser, protocol.CreateUserRequest{
		Name:          user.name,
		Email:         user.email,
		CPF:           user.cpf,
		Password:      seedPassword,
		Role:          user.role,
		WalletAddress: walletAddr,
		IdentityHash:  idHashHex,
	})
	if err != nil {
		return fmt.Errorf("cadastrar %s: %w", user.email, err)
	}
	companyID := defaultCompanyID
	if companyID == "" {
		companyID = "empresa-a"
	}
	if response.Success == "success" {
		var u protocol.UserResponse
		if json.Unmarshal(response.Payload, &u) == nil && u.CompanyID != "" {
			companyID = u.CompanyID
		}
		fmt.Printf("  [+] Conta criada: %s (empresa=%s, carteira=%s)\n", user.email, companyID, walletAddr)
	} else {
		fmt.Printf("  [~] Conta mantida: %s (%s)\n", user.email, response.Message)
	}

	return ensureUserOnChain(user, companyID, w)
}

func ensureUserOnChain(user seedUser, companyID string, w *chain.Wallet) error {
	identityKey := strings.TrimSpace(user.cpf)
	if identityKey == "" {
		identityKey = strings.ToLower(strings.TrimSpace(user.email))
	}
	if seedChainClient == nil || w == nil || seedChainSet[identityKey] {
		return nil
	}
	seedChainSet[identityKey] = true

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	registered, err := seedChainClient.Identity.IsRegistered(&bind.CallOpts{Context: ctx}, w.Address)
	if err != nil {
		return fmt.Errorf("consultar identidade on-chain de %s: %w", user.email, err)
	}
	if !registered {
		var roleCode uint8 = 1
		if user.role == models.RoleDriver {
			roleCode = 2
		}
		nonce, nErr := seedChainClient.PendingNonce(ctx, w.Address)
		if nErr != nil {
			return fmt.Errorf("obter nonce on-chain de %s: %w", user.email, nErr)
		}
		regTx, _, sErr := chain.SignRegisterIdentity(w, seedChainClient.Addresses.ChainID, nonce, seedChainClient.Addresses.IdentityAddr(), chain.IdentityHash(identityKey), companyID, roleCode)
		if sErr != nil {
			return fmt.Errorf("assinar registro on-chain de %s: %w", user.email, sErr)
		}
		if _, err := seedChainClient.SendRawTxAndWait(ctx, regTx); err != nil {
			return fmt.Errorf("registrar identidade on-chain de %s: %w", user.email, err)
		}

		maxApprove := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
		appNonce, nErr := seedChainClient.PendingNonce(ctx, w.Address)
		if nErr != nil {
			appNonce = nonce + 1
		}
		appTx, _, sErr := chain.SignApproveToken(w, seedChainClient.Addresses.ChainID, appNonce, seedChainClient.Addresses.TokenAddr(), seedChainClient.Addresses.EscrowAddr(), maxApprove)
		if sErr != nil {
			return fmt.Errorf("assinar approve de %s: %w", user.email, sErr)
		}
		if _, err := seedChainClient.SendRawTxAndWait(ctx, appTx); err != nil {
			return fmt.Errorf("aprovar escrow on-chain de %s: %w", user.email, err)
		}
	}

	if user.role == models.RolePassenger && seedMinter != nil {
		bal, bErr := seedChainClient.BalanceOf(ctx, w.Address)
		if bErr != nil {
			return fmt.Errorf("consultar saldo VJT de %s: %w", user.email, bErr)
		}
		if bal.Sign() == 0 {
			if _, mErr := seedChainClient.MintTokens(ctx, seedMinter, w.Address, big.NewInt(50000)); mErr != nil {
				return fmt.Errorf("mintar VJT para %s: %w", user.email, mErr)
			}
			fmt.Printf("  [$] Mint inicial de 50000 VJT (R$ 500,00) para %s (%s)\n", user.email, w.Address.Hex())
		}
	}
	return nil
}

// seedInitialOnChainRatings registra uma viagem histórica concluída na blockchain
// para que motoristas e passageira do seed já iniciem com notas reais e auditáveis.
func seedInitialOnChainRatings() error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	itinID := chain.IdentityHash("vaijunto-seed-initial-trip-v1")
	existing, err := seedChainClient.GetItinerary(ctx, itinID)
	if err != nil {
		return err
	}
	if existing.Status != 0 {
		return nil
	}

	wAlice, err := chain.DeterministicWallet("11111111111")
	if err != nil {
		return err
	}
	wAna, err := chain.DeterministicWallet("22222222222")
	if err != nil {
		return err
	}
	wBruno, err := chain.DeterministicWallet("44444444444")
	if err != nil {
		return err
	}
	wCarlos, err := chain.DeterministicWallet("66666666666")
	if err != nil {
		return err
	}

	// Mint auxiliar de 300 centavos (3 trechos x R$ 1,00) para preservar o saldo de R$ 500,00 da Alice.
	if _, err := seedChainClient.MintTokens(ctx, seedMinter, wAlice.Address, big.NewInt(300)); err != nil {
		return fmt.Errorf("mint auxiliar: %w", err)
	}

	dep := big.NewInt(time.Now().Add(-24 * time.Hour).Unix())
	segs := []bindings.VaiJuntoEscrowSegmentInput{
		{SegmentId: chain.IdentityHash("seed-seg-0"), Driver: wAna.Address, Company: common.Address{}, PriceCents: big.NewInt(100), DepartureAt: dep},
		{SegmentId: chain.IdentityHash("seed-seg-1"), Driver: wBruno.Address, Company: common.Address{}, PriceCents: big.NewInt(100), DepartureAt: dep},
		{SegmentId: chain.IdentityHash("seed-seg-2"), Driver: wCarlos.Address, Company: common.Address{}, PriceCents: big.NewInt(100), DepartureAt: dep},
	}

	sendSigned := func(w *chain.Wallet, build func(nonce uint64) (string, error)) error {
		nonce, nErr := seedChainClient.PendingNonce(ctx, w.Address)
		if nErr != nil {
			return nErr
		}
		raw, bErr := build(nonce)
		if bErr != nil {
			return bErr
		}
		_, sErr := seedChainClient.SendRawTxAndWait(ctx, raw)
		return sErr
	}

	chainID := seedChainClient.Addresses.ChainID
	escrowAddr := seedChainClient.Addresses.EscrowAddr()
	repAddr := seedChainClient.Addresses.ReputationAddr()

	if err := sendSigned(wAlice, func(n uint64) (string, error) {
		raw, _, e := chain.SignCreateItinerary(wAlice, chainID, n, escrowAddr, itinID, segs)
		return raw, e
	}); err != nil {
		return fmt.Errorf("createItinerary seed: %w", err)
	}

	drivers := []*chain.Wallet{wAna, wBruno, wCarlos}
	for idx, dw := range drivers {
		segIdx := big.NewInt(int64(idx))
		if err := sendSigned(dw, func(n uint64) (string, error) {
			raw, _, e := chain.SignCompleteSegment(dw, chainID, n, escrowAddr, itinID, segIdx)
			return raw, e
		}); err != nil {
			return fmt.Errorf("completeSegment %d: %w", idx, err)
		}
	}

	driverRatings := []struct {
		segIdx  int64
		score   uint8
		comment string
	}{
		{0, 5, "Viagem pontual e motorista muito atenciosa."},
		{1, 4, "Ótima carona até Lençóis, carro confortável."},
		{2, 5, "Excelente condução e chegada no horário."},
	}
	for _, r := range driverRatings {
		if err := sendSigned(wAlice, func(n uint64) (string, error) {
			raw, _, e := chain.SignRateDriver(wAlice, chainID, n, repAddr, itinID, big.NewInt(r.segIdx), r.score, r.comment)
			return raw, e
		}); err != nil {
			return fmt.Errorf("rateDriver seg %d: %w", r.segIdx, err)
		}
	}

	if err := sendSigned(wAna, func(n uint64) (string, error) {
		raw, _, e := chain.SignRatePassenger(wAna, chainID, n, repAddr, itinID, big.NewInt(0), 5, "Passageira pontual e educada.")
		return raw, e
	}); err != nil {
		return fmt.Errorf("ratePassenger: %w", err)
	}

	fmt.Println("\n[+] Avaliações iniciais registradas na blockchain (Ana: 5.0, Bruno: 4.0, Carlos: 5.0, Alice: 5.0).")
	return nil
}

func seedDriver(address, companyID string, driver seedUser, vehicle protocol.CreateVehicleRequest, ride protocol.CreateRideRequest) error {
	if err := registerUser(address, companyID, driver); err != nil {
		return err
	}

	tcpClient, err := dialWithRetry(address)
	if err != nil {
		return fmt.Errorf("conectar para preparar motorista %s em %s: %w", driver.email, address, err)
	}
	defer tcpClient.Close()

	if response, err := send(tcpClient, protocol.ActionLogin, protocol.LoginRequest{Email: driver.email, Password: seedPassword}); err != nil {
		return fmt.Errorf("login de %s: %w", driver.email, err)
	} else if response.Success != "success" {
		return fmt.Errorf("login de %s recusado: %s", driver.email, response.Message)
	}

	if err := ensureVehicle(tcpClient, vehicle); err != nil {
		return fmt.Errorf("veiculo de %s: %w", driver.email, err)
	}
	if err := ensureRide(tcpClient, ride); err != nil {
		return fmt.Errorf("carona de %s: %w", driver.email, err)
	}

	return nil
}

func ensureRideOnAddress(address string, driver seedUser, ride protocol.CreateRideRequest) error {
	tcpClient, err := dialWithRetry(address)
	if err != nil {
		return fmt.Errorf("conectar para publicar carona de %s em %s: %w", driver.email, address, err)
	}
	defer tcpClient.Close()

	if response, err := send(tcpClient, protocol.ActionLogin, protocol.LoginRequest{Email: driver.email, Password: seedPassword}); err != nil {
		return err
	} else if response.Success != "success" {
		return errors.New(response.Message)
	}

	return ensureRide(tcpClient, ride)
}

func ensureVehicle(tcpClient *client.TCPClient, vehicle protocol.CreateVehicleRequest) error {
	response, err := send(tcpClient, protocol.ActionGetMyVehicle, nil)
	if err != nil {
		return err
	}
	if response.Success == "success" {
		var existing models.Vehicle
		if err := json.Unmarshal(response.Payload, &existing); err == nil {
			if existing.SeatCapacity < vehicle.SeatCapacity {
				updateResp, err := send(tcpClient, protocol.ActionUpdateVehicle, vehicle)
				if err != nil {
					return err
				}
				if updateResp.Success != "success" {
					return errors.New(updateResp.Message)
				}
				fmt.Printf("  [+] Veiculo atualizado para capacidade %d: %s\n", vehicle.SeatCapacity, vehicle.Plate)
				return nil
			}
		}
		fmt.Printf("  [~] Veiculo ja existente: %s\n", vehicle.Plate)
		return nil
	}

	response, err = send(tcpClient, protocol.ActionRegisterVehicle, vehicle)
	if err != nil {
		return err
	}
	if response.Success != "success" {
		return errors.New(response.Message)
	}
	fmt.Printf("  [+] Veiculo cadastrado: %s (%s)\n", vehicle.Plate, vehicle.Model)
	return nil
}

func ensureRide(tcpClient *client.TCPClient, ride protocol.CreateRideRequest) error {
	response, err := send(tcpClient, protocol.ActionListMyRides, nil)
	if err != nil {
		return err
	}
	if response.Success != "success" {
		return errors.New(response.Message)
	}

	var rides []models.Ride
	if err := json.Unmarshal(response.Payload, &rides); err != nil {
		return fmt.Errorf("interpretar caronas existentes: %w", err)
	}
	for _, existingRide := range rides {
		if sameSeedRide(existingRide, ride) {
			hasSeats := false
			for _, seg := range existingRide.Segments {
				if seg.AvailableSeats > 0 {
					hasSeats = true
					break
				}
			}
			if hasSeats {
				fmt.Printf("  [~] Carona ja publicada com vagas (%s -> %s)\n", ride.Segments[0].Origin, ride.Segments[len(ride.Segments)-1].Destination)
				return nil
			}
			fmt.Printf("  [!] Carona esgotada por testes anteriores. Cancelando para recriar (%s -> %s)\n", ride.Segments[0].Origin, ride.Segments[len(ride.Segments)-1].Destination)
			_, _ = send(tcpClient, protocol.ActionCancelRide, protocol.CancelRideRequest{RideID: existingRide.ID})
		}
	}

	response, err = send(tcpClient, protocol.ActionCreateRide, ride)
	if err != nil {
		return err
	}
	if response.Success != "success" {
		return errors.New(response.Message)
	}
	fmt.Printf("  [+] Carona publicada: %s -> %s (partida: %s)\n",
		ride.Segments[0].Origin,
		ride.Segments[len(ride.Segments)-1].Destination,
		ride.DepartureAt.Format("15:04"),
	)
	return nil
}

func sameSeedRide(existing models.Ride, expected protocol.CreateRideRequest) bool {
	if !existing.DepartureAt.Equal(expected.DepartureAt) || len(existing.Segments) != len(expected.Segments) {
		return false
	}

	for index, expectedStage := range expected.Segments {
		existingStage := existing.Segments[index]
		if existingStage.Origin != expectedStage.Origin ||
			existingStage.Destination != expectedStage.Destination ||
			!existingStage.DepartureAt.Equal(expectedStage.DepartureAt) ||
			!existingStage.ArrivalAt.Equal(expectedStage.ArrivalAt) ||
			existingStage.PriceCents != expectedStage.PriceCents {
			return false
		}
	}

	return true
}

func send(tcpClient *client.TCPClient, action protocol.Action, body any) (protocol.Response, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return protocol.Response{}, err
	}
	return tcpClient.Send(protocol.Request{Action: action, Payload: payload})
}

func anaRide(date time.Time) protocol.CreateRideRequest {
	departure := time.Date(date.Year(), date.Month(), date.Day(), 7, 0, 0, 0, time.Local)
	arrivalFeira := departure.Add(60 * time.Minute)
	departureFeira := arrivalFeira.Add(15 * time.Minute)
	arrivalVitoria := departureFeira.Add(4 * time.Hour)
	return protocol.CreateRideRequest{
		DepartureAt: departure,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.Alagoinhas, Destination: enum.FeiraDeSantana, DepartureAt: departure, ArrivalAt: arrivalFeira, PriceCents: 2000, AvailableSeats: 3},
			{Origin: enum.FeiraDeSantana, Destination: enum.VitoriaDaConquista, DepartureAt: departureFeira, ArrivalAt: arrivalVitoria, PriceCents: 6500, AvailableSeats: 3},
		},
	}
}

func brunoRide(date time.Time) protocol.CreateRideRequest {
	departure := time.Date(date.Year(), date.Month(), date.Day(), 6, 0, 0, 0, time.Local)
	arrivalFeira := departure.Add(2*time.Hour + 30*time.Minute)
	departureFeira := arrivalFeira.Add(15 * time.Minute)
	arrivalLauro := departureFeira.Add(90 * time.Minute)
	return protocol.CreateRideRequest{
		DepartureAt: departure,
		Segments: []protocol.CreateStageRequest{
			{Origin: enum.Jequie, Destination: enum.FeiraDeSantana, DepartureAt: departure, ArrivalAt: arrivalFeira, PriceCents: 4500, AvailableSeats: 3},
			{Origin: enum.FeiraDeSantana, Destination: enum.LauroDeFreitas, DepartureAt: departureFeira, ArrivalAt: arrivalLauro, PriceCents: 3000, AvailableSeats: 3},
		},
	}
}
