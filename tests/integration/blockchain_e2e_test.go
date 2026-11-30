package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/consortium"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/enum"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/protocol"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/server"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/google/uuid"
)

func startChainEnabledNode(t *testing.T, companyID, rpcURL, contractsPath string) *TestNode {
	t.Helper()
	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("[%s] mkdir: %v", companyID, err)
	}
	srv, err := server.NewServerWithConfig(server.ServerConfig{
		CompanyID:     companyID,
		TCPAddr:       "127.0.0.1:0",
		HTTPAddr:      "127.0.0.1:0",
		UsersPath:     filepath.Join(dataDir, "users.json"),
		LockTTL:       5 * time.Second,
		HTTPTimeout:   5 * time.Second,
		ChainRPC:      rpcURL,
		ContractsPath: contractsPath,
	})
	if err != nil {
		t.Fatalf("[%s] NewServerWithConfig: %v", companyID, err)
	}
	go func() { _ = srv.Start() }()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if srv.TCPAddr() != "127.0.0.1:0" && srv.HTTPAddr() != "127.0.0.1:0" && srv.TCPAddr() != "" && srv.HTTPAddr() != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return &TestNode{CompanyID: companyID, Server: srv, DataDir: dataDir}
}

func registerUserWithWallet(t *testing.T, tcpAddr, name, email string, role models.UserRole, w *chain.Wallet, plate string) (*TestTCPClient, protocol.UserResponse) {
	t.Helper()
	cli, err := ConnectTestTCPClient(tcpAddr)
	if err != nil {
		t.Fatalf("connect %s: %v", email, err)
	}
	t.Cleanup(func() { _ = cli.Close() })

	resp, err := cli.Send(protocol.ActionRegisterUser, protocol.CreateUserRequest{
		Name:          name,
		Email:         email,
		Password:      "Senha@123",
		Role:          role,
		WalletAddress: w.Address.Hex(),
		IdentityHash:  fmt.Sprintf("0x%x", chain.IdentityHash(email)),
	})
	if err != nil || resp.Success != "success" {
		t.Fatalf("register %s: err=%v msg=%s", email, err, resp.Message)
	}

	loginResp, err := cli.Send(protocol.ActionLogin, protocol.LoginRequest{Email: email, Password: "Senha@123"})
	if err != nil || loginResp.Success != "success" {
		t.Fatalf("login %s: err=%v msg=%s", email, err, loginResp.Message)
	}
	var user protocol.UserResponse
	_ = json.Unmarshal(loginResp.Payload, &user)

	if role == models.RoleDriver {
		vr, err := cli.Send(protocol.ActionRegisterVehicle, protocol.CreateVehicleRequest{
			Plate: plate, Model: "Sedan Chain", Color: "Azul", SeatCapacity: 4,
		})
		if err != nil || vr.Success != "success" {
			t.Fatalf("register vehicle %s: err=%v msg=%s", email, err, vr.Message)
		}
	}
	return cli, user
}

func TestConsortium2PCWithBesuEscrowAndReputation(t *testing.T) {
	probeCtx, probeCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer probeCancel()
	probe, err := ethclient.DialContext(probeCtx, "http://localhost:8545")
	if err != nil {
		t.Skipf("Besu indisponível em localhost:8545: %v", err)
	}
	if _, err := probe.ChainID(probeCtx); err != nil {
		probe.Close()
		t.Skipf("Besu não respondeu ao ChainID: %v", err)
	}
	probe.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	deployer, _ := chain.NewRandomWallet()
	addrs, err := chain.DeployAll(ctx, "http://localhost:8545", deployer, chain.DefaultChainID)
	if err != nil {
		t.Fatalf("DeployAll: %v", err)
	}
	contractsPath := filepath.Join(t.TempDir(), "contracts.json")
	if err := chain.SaveAddresses(contractsPath, addrs); err != nil {
		t.Fatalf("SaveAddresses: %v", err)
	}

	nodeA := startChainEnabledNode(t, "empresa-a", "http://localhost:8545", contractsPath)
	nodeB := startChainEnabledNode(t, "empresa-b", "http://localhost:8547", contractsPath)
	nodeA.Server.Peers().Add(consortium.Peer{CompanyID: "empresa-b", InternalURL: "http://" + nodeB.Server.HTTPAddr()})
	nodeB.Server.Peers().Add(consortium.Peer{CompanyID: "empresa-a", InternalURL: "http://" + nodeA.Server.HTTPAddr()})

	hc := &http.Client{Timeout: time.Second}
	for _, hURL := range []string{"http://" + nodeA.Server.HTTPAddr() + "/internal/v1/health", "http://" + nodeB.Server.HTTPAddr() + "/internal/v1/health"} {
		for i := 0; i < 30; i++ {
			if r, err := hc.Get(hURL); err == nil && r.StatusCode == 200 {
				_ = r.Body.Close()
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
	}

	clientA, err := chain.Dial(ctx, "http://localhost:8545", addrs)
	if err != nil {
		t.Fatalf("Dial besu-a: %v", err)
	}
	defer clientA.Close()

	clientC, err := chain.Dial(ctx, "http://localhost:8549", addrs)
	if err != nil {
		t.Fatalf("Dial besu-c: %v", err)
	}
	defer clientC.Close()

	wDrvA, _ := chain.NewRandomWallet()
	wDrvB, _ := chain.NewRandomWallet()
	wAlice, _ := chain.NewRandomWallet()

	if _, err := clientA.MintTokens(ctx, deployer, wAlice.Address, big.NewInt(15000)); err != nil {
		t.Fatalf("MintTokens: %v", err)
	}

	// Registro + approve on-chain da Alice pelo protocolo TCP (get_chain_info + submit_signed_tx)
	drvACli, _ := registerUserWithWallet(t, nodeA.Server.TCPAddr(), "Ana Chain", "ana-chain@test.com", models.RoleDriver, wDrvA, "CHN-1A01")
	drvBCli, drvBUser := registerUserWithWallet(t, nodeB.Server.TCPAddr(), "Bruno Chain", "bruno-chain@test.com", models.RoleDriver, wDrvB, "CHN-2B02")
	aliceCli, _ := registerUserWithWallet(t, nodeA.Server.TCPAddr(), "Alice Chain", "alice-chain@test.com", models.RolePassenger, wAlice, "")

	regOnChain := func(cli *TestTCPClient, w *chain.Wallet, email, comp string, role uint8) {
		infoResp, err := cli.Send(protocol.ActionGetChainInfo, protocol.GetChainInfoRequest{WalletAddress: w.Address.Hex()})
		if err != nil || infoResp.Success != "success" {
			t.Fatalf("get_chain_info: err=%v msg=%s", err, infoResp.Message)
		}
		var info protocol.ChainInfoResponse
		_ = json.Unmarshal(infoResp.Payload, &info)

		regTx, _, _ := chain.SignRegisterIdentity(w, info.ChainID, info.Nonce, common.HexToAddress(info.IdentityAddress), chain.IdentityHash(email), comp, role)
		if r, err := cli.Send(protocol.ActionSubmitSignedTx, protocol.SubmitSignedTxRequest{SignedTx: regTx}); err != nil || r.Success != "success" {
			t.Fatalf("submit register: err=%v msg=%s", err, r.Message)
		}
		maxApp := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
		appTx, _, _ := chain.SignApproveToken(w, info.ChainID, info.Nonce+1, common.HexToAddress(info.TokenAddress), common.HexToAddress(info.EscrowAddress), maxApp)
		if r, err := cli.Send(protocol.ActionSubmitSignedTx, protocol.SubmitSignedTxRequest{SignedTx: appTx}); err != nil || r.Success != "success" {
			t.Fatalf("submit approve: err=%v msg=%s", err, r.Message)
		}
	}
	regOnChain(drvACli, wDrvA, "ana-chain@test.com", "empresa-a", 2)
	regOnChain(drvBCli, wDrvB, "bruno-chain@test.com", "empresa-b", 2)
	regOnChain(aliceCli, wAlice, "alice-chain@test.com", "empresa-a", 1)

	now := time.Now().Add(48 * time.Hour).Truncate(time.Hour)
	rAResp, _ := drvACli.Send(protocol.ActionCreateRide, protocol.CreateRideRequest{
		DepartureAt: now,
		Segments: []protocol.CreateStageRequest{{
			Origin: enum.Salvador, Destination: enum.FeiraDeSantana,
			DepartureAt: now, ArrivalAt: now.Add(90 * time.Minute),
			PriceCents: 3500, AvailableSeats: 2,
		}},
	})
	var rideA models.Ride
	_ = json.Unmarshal(rAResp.Payload, &rideA)

	rBResp, _ := drvBCli.Send(protocol.ActionCreateRide, protocol.CreateRideRequest{
		DepartureAt: now.Add(2 * time.Hour),
		Segments: []protocol.CreateStageRequest{{
			Origin: enum.FeiraDeSantana, Destination: enum.Lencois,
			DepartureAt: now.Add(2 * time.Hour), ArrivalAt: now.Add(5 * time.Hour),
			PriceCents: 6500, AvailableSeats: 2,
		}},
	})
	var rideB models.Ride
	_ = json.Unmarshal(rBResp.Payload, &rideB)

	searchResp, _ := aliceCli.Send(protocol.ActionSearchItineraries, protocol.SearchItinerariesRequest{
		Origin: enum.Salvador, Destination: enum.Lencois, Date: now,
	})
	var its []protocol.ItineraryResponse
	_ = json.Unmarshal(searchResp.Payload, &its)
	if len(its) == 0 || len(its[0].Segments) != 2 || its[0].Segments[1].DriverWallet != wDrvB.Address.Hex() {
		t.Fatalf("DriverWallet não propagado no search_itineraries: %+v", its)
	}

	buildEscrowTx := func(resID uuid.UUID) string {
		ir, _ := aliceCli.Send(protocol.ActionGetChainInfo, protocol.GetChainInfoRequest{WalletAddress: wAlice.Address.Hex()})
		var ci protocol.ChainInfoResponse
		_ = json.Unmarshal(ir.Payload, &ci)
		segsInput := []bindings.VaiJuntoEscrowSegmentInput{
			{SegmentId: chain.UUIDToBytes32(rideA.Segments[0].ID), Driver: wDrvA.Address, PriceCents: big.NewInt(3500), DepartureAt: big.NewInt(rideA.Segments[0].DepartureAt.Unix())},
			{SegmentId: chain.UUIDToBytes32(rideB.Segments[0].ID), Driver: wDrvB.Address, PriceCents: big.NewInt(6500), DepartureAt: big.NewInt(rideB.Segments[0].DepartureAt.Unix())},
		}
		txHex, _, err := chain.SignCreateItinerary(wAlice, ci.ChainID, ci.Nonce, common.HexToAddress(ci.EscrowAddress), chain.UUIDToBytes32(resID), segsInput)
		if err != nil {
			t.Fatalf("SignCreateItinerary: %v", err)
		}
		return txHex
	}

	reservedSegs := []models.ReservedSegment{
		{RideID: rideA.ID, SegmentID: rideA.Segments[0].ID, CompanyID: "empresa-a"},
		{RideID: rideB.ID, SegmentID: rideB.Segments[0].ID, CompanyID: "empresa-b"},
	}

	// 1. Reserva legítima (2PC + Escrow)
	resID1 := uuid.New()
	book1, err := aliceCli.Send(protocol.ActionConfirmReservation, protocol.ConfirmReservationRequest{
		ReservationID: resID1,
		Segments:      reservedSegs,
		SignedTx:      buildEscrowTx(resID1),
	})
	if err != nil || book1.Success != "success" {
		t.Fatalf("confirm_reservation com escrow falhou: err=%v msg=%s", err, book1.Message)
	}
	if bA, _ := clientC.BalanceOf(ctx, wAlice.Address); bA.Int64() != 5000 {
		t.Fatalf("saldo Alice em besu-c esperado 5000, obteve %v", bA)
	}

	// 2. Tentativa de gasto duplo: saldo 5000 < 10000 -> Escrow reverte e 2PC preserva 1 assento em A e B
	resID2 := uuid.New()
	book2, err := aliceCli.Send(protocol.ActionConfirmReservation, protocol.ConfirmReservationRequest{
		ReservationID: resID2,
		Segments:      reservedSegs,
		SignedTx:      buildEscrowTx(resID2),
	})
	if err != nil || book2.Success != "error" {
		t.Fatalf("gasto duplo deveria ter falhado no escrow + 2PC")
	}
	sA, _ := nodeA.Server.Repository().GetRideByID(rideA.ID)
	sB, _ := nodeB.Server.Repository().GetRideByID(rideB.ID)
	if sA.Segments[0].AvailableSeats != 1 || sB.Segments[0].AvailableSeats != 1 {
		t.Fatalf("assentos não preservados após rollback 2PC/Escrow: A=%d B=%d", sA.Segments[0].AvailableSeats, sB.Segments[0].AvailableSeats)
	}

	// 3. Conclusão por trecho (Motorista A -> dinheiro retido; Motorista B -> liquidação atômica)
	finishWithChain := func(cli *TestTCPClient, w *chain.Wallet, rideID, segID uuid.UUID, segIndex int) {
		ir, _ := cli.Send(protocol.ActionGetChainInfo, protocol.GetChainInfoRequest{WalletAddress: w.Address.Hex()})
		var ci protocol.ChainInfoResponse
		_ = json.Unmarshal(ir.Payload, &ci)
		txHex, _, _ := chain.SignCompleteSegment(w, ci.ChainID, ci.Nonce, common.HexToAddress(ci.EscrowAddress), chain.UUIDToBytes32(resID1), big.NewInt(int64(segIndex)))
		resp, err := cli.Send(protocol.ActionFinishSegment, protocol.FinishSegmentRequest{
			RideID: rideID, SegmentID: segID, SignedTxs: []string{txHex},
		})
		if err != nil || resp.Success != "success" {
			t.Fatalf("finish_segment falhou: err=%v msg=%s", err, resp.Message)
		}
	}

	finishWithChain(drvACli, wDrvA, rideA.ID, rideA.Segments[0].ID, 0)
	if b, _ := clientC.BalanceOf(ctx, wDrvA.Address); b.Int64() != 0 {
		t.Fatalf("Motorista A não deveria receber antes do trecho 1, obteve %v", b)
	}

	finishWithChain(drvBCli, wDrvB, rideB.ID, rideB.Segments[0].ID, 1)
	bDrvA, _ := clientC.BalanceOf(ctx, wDrvA.Address)
	bDrvB, _ := clientC.BalanceOf(ctx, wDrvB.Address)
	bEscrow, _ := clientC.BalanceOf(ctx, addrs.EscrowAddr())
	if bDrvA.Int64() != 3500 || bDrvB.Int64() != 6500 || bEscrow.Int64() != 0 {
		t.Fatalf("liquidação tudo-ou-nada incorreta: drvA=%v drvB=%v escrow=%v", bDrvA, bDrvB, bEscrow)
	}

	// 4. Avaliação on-chain do Motorista B e consulta via Empresa A
	ir, _ := aliceCli.Send(protocol.ActionGetChainInfo, protocol.GetChainInfoRequest{WalletAddress: wAlice.Address.Hex()})
	var ci protocol.ChainInfoResponse
	_ = json.Unmarshal(ir.Payload, &ci)
	rateTx, _, _ := chain.SignRateDriver(wAlice, ci.ChainID, ci.Nonce, common.HexToAddress(ci.ReputationAddress), chain.UUIDToBytes32(resID1), big.NewInt(1), 5, "Excelente na blockchain!")
	rateResp, err := aliceCli.Send(protocol.ActionRateDriver, protocol.RateDriverRequest{
		ReservationID: resID1,
		RideID:        rideB.ID,
		SegmentID:     rideB.Segments[0].ID,
		DriverID:      drvBUser.ID,
		Score:         5,
		Comment:       "Excelente na blockchain!",
		SignedTx:      rateTx,
	})
	if err != nil || rateResp.Success != "success" {
		t.Fatalf("rate_driver on-chain falhou: err=%v msg=%s", err, rateResp.Message)
	}

	repResp, err := drvACli.Send(protocol.ActionGetUserReputation, protocol.GetUserReputationRequest{
		UserID:        drvBUser.ID,
		WalletAddress: wDrvB.Address.Hex(),
	})
	if err != nil || repResp.Success != "success" {
		t.Fatalf("get_user_reputation falhou: err=%v msg=%s", err, repResp.Message)
	}
	var rep models.UserReputation
	_ = json.Unmarshal(repResp.Payload, &rep)
	if rep.TotalRatings != 1 || rep.AverageScore != 5.0 {
		t.Fatalf("reputação on-chain inesperada: %+v", rep)
	}
}
