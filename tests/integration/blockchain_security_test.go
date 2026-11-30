package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/consortium"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/enum"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/protocol"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/google/uuid"
)

func probeBesuOrSkip(t *testing.T, rpcURL string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	eth, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		t.Skipf("Besu unavailable at %s: %v", rpcURL, err)
	}
	defer eth.Close()
	if _, err := eth.ChainID(ctx); err != nil {
		t.Skipf("Besu unreachable at %s: %v", rpcURL, err)
	}
}

func waitHealthy(addr string) {
	hc := &http.Client{Timeout: time.Second}
	url := "http://" + addr + "/internal/v1/health"
	for i := 0; i < 30; i++ {
		if r, err := hc.Get(url); err == nil {
			_ = r.Body.Close()
			if r.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestSecurityDoubleSpendPrevented(t *testing.T) {
	probeBesuOrSkip(t, "http://localhost:8545")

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
	waitHealthy(nodeA.Server.HTTPAddr())
	waitHealthy(nodeB.Server.HTTPAddr())

	ccA, err := chain.Dial(ctx, "http://localhost:8545", addrs)
	if err != nil {
		t.Fatalf("Dial besu-a: %v", err)
	}
	defer ccA.Close()

	ccC, err := chain.Dial(ctx, "http://localhost:8549", addrs)
	if err != nil {
		t.Fatalf("Dial besu-c: %v", err)
	}
	defer ccC.Close()

	wDrvA, _ := chain.NewRandomWallet()
	wDrvB, _ := chain.NewRandomWallet()
	wAlice, _ := chain.NewRandomWallet()

	// Alice has exact balance for only ONE 3000-cent ride.
	if _, err := ccA.MintTokens(ctx, deployer, wAlice.Address, big.NewInt(3000)); err != nil {
		t.Fatalf("MintTokens: %v", err)
	}

	drvACli, _ := registerUserWithWallet(t, nodeA.Server.TCPAddr(), "DrvA", "drva-ds@test.com", models.RoleDriver, wDrvA, "DSA-1111")
	drvBCli, _ := registerUserWithWallet(t, nodeB.Server.TCPAddr(), "DrvB", "drvb-ds@test.com", models.RoleDriver, wDrvB, "DSB-2222")
	aliceCliA, _ := registerUserWithWallet(t, nodeA.Server.TCPAddr(), "AliceA", "alicea-ds@test.com", models.RolePassenger, wAlice, "")
	aliceCliB, _ := registerUserWithWallet(t, nodeB.Server.TCPAddr(), "AliceB", "aliceb-ds@test.com", models.RolePassenger, wAlice, "")

	regApprove := func(cli *TestTCPClient, w *chain.Wallet, id string, comp string, role uint8) {
		ir, err := cli.Send(protocol.ActionGetChainInfo, protocol.GetChainInfoRequest{WalletAddress: w.Address.Hex()})
		if err != nil || ir.Success != "success" {
			t.Fatalf("get_chain_info: %v %s", err, ir.Message)
		}
		var info protocol.ChainInfoResponse
		_ = json.Unmarshal(ir.Payload, &info)

		regTx, _, _ := chain.SignRegisterIdentity(w, info.ChainID, info.Nonce, common.HexToAddress(info.IdentityAddress), chain.IdentityHash(id), comp, role)
		if r, err := cli.Send(protocol.ActionSubmitSignedTx, protocol.SubmitSignedTxRequest{SignedTx: regTx}); err != nil || r.Success != "success" {
			t.Fatalf("submit register: %v %s", err, r.Message)
		}
		appTx, _, _ := chain.SignApproveToken(w, info.ChainID, info.Nonce+1, common.HexToAddress(info.TokenAddress), common.HexToAddress(info.EscrowAddress), big.NewInt(100000))
		if r, err := cli.Send(protocol.ActionSubmitSignedTx, protocol.SubmitSignedTxRequest{SignedTx: appTx}); err != nil || r.Success != "success" {
			t.Fatalf("submit approve: %v %s", err, r.Message)
		}
	}
	regApprove(drvACli, wDrvA, "drva-ds", "empresa-a", 2)
	regApprove(drvBCli, wDrvB, "drvb-ds", "empresa-b", 2)
	regApprove(aliceCliA, wAlice, "alice-ds", "empresa-a", 1)

	dep := time.Now().Add(24 * time.Hour).Truncate(time.Hour)
	rAResp, _ := drvACli.Send(protocol.ActionCreateRide, protocol.CreateRideRequest{
		DepartureAt: dep,
		Segments: []protocol.CreateStageRequest{{
			Origin: enum.Salvador, Destination: enum.FeiraDeSantana,
			DepartureAt: dep, ArrivalAt: dep.Add(time.Hour),
			PriceCents: 3000, AvailableSeats: 2,
		}},
	})
	var rideA models.Ride
	_ = json.Unmarshal(rAResp.Payload, &rideA)

	rBResp, _ := drvBCli.Send(protocol.ActionCreateRide, protocol.CreateRideRequest{
		DepartureAt: dep,
		Segments: []protocol.CreateStageRequest{{
			Origin: enum.Salvador, Destination: enum.Alagoinhas,
			DepartureAt: dep, ArrivalAt: dep.Add(2 * time.Hour),
			PriceCents: 3000, AvailableSeats: 2,
		}},
	})
	var rideB models.Ride
	_ = json.Unmarshal(rBResp.Payload, &rideB)

	baseNonce, err := ccA.PendingNonce(ctx, wAlice.Address)
	if err != nil {
		t.Fatalf("PendingNonce: %v", err)
	}

	resID1 := uuid.New()
	tx1, _, err := chain.SignCreateItinerary(wAlice, chain.DefaultChainID, baseNonce, addrs.EscrowAddr(), chain.UUIDToBytes32(resID1), []bindings.VaiJuntoEscrowSegmentInput{
		{SegmentId: chain.UUIDToBytes32(rideA.Segments[0].ID), Driver: wDrvA.Address, PriceCents: big.NewInt(3000), DepartureAt: big.NewInt(dep.Unix())},
	})
	if err != nil {
		t.Fatalf("SignCreateItinerary 1: %v", err)
	}

	// Distinct valid nonce (+1) attempting to spend the same 3000 cents concurrently.
	resID2 := uuid.New()
	tx2, _, err := chain.SignCreateItinerary(wAlice, chain.DefaultChainID, baseNonce+1, addrs.EscrowAddr(), chain.UUIDToBytes32(resID2), []bindings.VaiJuntoEscrowSegmentInput{
		{SegmentId: chain.UUIDToBytes32(rideB.Segments[0].ID), Driver: wDrvB.Address, PriceCents: big.NewInt(3000), DepartureAt: big.NewInt(dep.Unix())},
	})
	if err != nil {
		t.Fatalf("SignCreateItinerary 2: %v", err)
	}

	var wg sync.WaitGroup
	results := make(chan bool, 2)
	wg.Add(2)

	go func() {
		defer wg.Done()
		r, err := aliceCliA.Send(protocol.ActionConfirmReservation, protocol.ConfirmReservationRequest{
			ReservationID: resID1,
			Segments:      []models.ReservedSegment{{RideID: rideA.ID, SegmentID: rideA.Segments[0].ID, CompanyID: "empresa-a"}},
			SignedTx:      tx1,
		})
		results <- (err == nil && r.Success == "success")
	}()

	go func() {
		defer wg.Done()
		time.Sleep(100 * time.Millisecond)
		r, err := aliceCliB.Send(protocol.ActionConfirmReservation, protocol.ConfirmReservationRequest{
			ReservationID: resID2,
			Segments:      []models.ReservedSegment{{RideID: rideB.ID, SegmentID: rideB.Segments[0].ID, CompanyID: "empresa-b"}},
			SignedTx:      tx2,
		})
		results <- (err == nil && r.Success == "success")
	}()

	wg.Wait()
	close(results)

	successes := 0
	for ok := range results {
		if ok {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected strictly 1 reservation to succeed under double-spend, got %d", successes)
	}

	bal, err := ccC.BalanceOf(ctx, wAlice.Address)
	if err != nil || bal.Int64() != 0 {
		t.Fatalf("expected Alice balance 0 on besu-c, got %v (err=%v)", bal, err)
	}

	// Verify 2PC rollback released the seat on the failed reservation.
	srA, _ := aliceCliA.Send(protocol.ActionSearchItineraries, protocol.SearchItinerariesRequest{
		Origin: enum.Salvador, Destination: enum.FeiraDeSantana, Date: dep,
	})
	var itA []protocol.ItineraryResponse
	_ = json.Unmarshal(srA.Payload, &itA)

	srB, _ := aliceCliB.Send(protocol.ActionSearchItineraries, protocol.SearchItinerariesRequest{
		Origin: enum.Salvador, Destination: enum.Alagoinhas, Date: dep,
	})
	var itB []protocol.ItineraryResponse
	_ = json.Unmarshal(srB.Payload, &itB)

	seatsA := itA[0].Segments[0].AvailableSeats
	seatsB := itB[0].Segments[0].AvailableSeats
	if seatsA+seatsB != 3 {
		t.Fatalf("expected total remaining seats 3 (1 consumed + 2 rolled back), got A=%d B=%d", seatsA, seatsB)
	}
}

func TestSecurityAntiImpersonationAndDuplicateRating(t *testing.T) {
	probeBesuOrSkip(t, "http://localhost:8545")

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	deployer, _ := chain.NewRandomWallet()
	addrs, err := chain.DeployAll(ctx, "http://localhost:8545", deployer, chain.DefaultChainID)
	if err != nil {
		t.Fatalf("DeployAll: %v", err)
	}
	cc, err := chain.Dial(ctx, "http://localhost:8545", addrs)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer cc.Close()

	passenger, _ := chain.NewRandomWallet()
	driver, _ := chain.NewRandomWallet()
	attacker, _ := chain.NewRandomWallet()

	if _, err := cc.MintTokens(ctx, deployer, passenger.Address, big.NewInt(5000)); err != nil {
		t.Fatalf("MintTokens: %v", err)
	}

	paxNonce, _ := cc.PendingNonce(ctx, passenger.Address)
	appTx, _, _ := chain.SignApproveToken(passenger, chain.DefaultChainID, paxNonce, addrs.TokenAddr(), addrs.EscrowAddr(), big.NewInt(5000))
	if _, err := cc.SendRawTxAndWait(ctx, appTx); err != nil {
		t.Fatalf("approve: %v", err)
	}

	itinID := chain.UUIDToBytes32(uuid.New())
	segID := chain.UUIDToBytes32(uuid.New())
	paxNonce++
	createTx, _, _ := chain.SignCreateItinerary(passenger, chain.DefaultChainID, paxNonce, addrs.EscrowAddr(), itinID, []bindings.VaiJuntoEscrowSegmentInput{
		{SegmentId: segID, Driver: driver.Address, PriceCents: big.NewInt(2000), DepartureAt: big.NewInt(time.Now().Add(2 * time.Hour).Unix())},
	})
	if _, err := cc.SendRawTxAndWait(ctx, createTx); err != nil {
		t.Fatalf("createItinerary: %v", err)
	}

	// Attacker tries to impersonate driver to complete segment.
	atkNonce, _ := cc.PendingNonce(ctx, attacker.Address)
	forgedComplete, _, _ := chain.SignCompleteSegment(attacker, chain.DefaultChainID, atkNonce, addrs.EscrowAddr(), itinID, big.NewInt(0))
	if _, err := cc.SendRawTxAndWait(ctx, forgedComplete); err == nil {
		t.Fatalf("expected forged completeSegment by attacker to revert")
	}

	// Legitimate driver completes segment.
	drvNonce, _ := cc.PendingNonce(ctx, driver.Address)
	compTx, _, _ := chain.SignCompleteSegment(driver, chain.DefaultChainID, drvNonce, addrs.EscrowAddr(), itinID, big.NewInt(0))
	if _, err := cc.SendRawTxAndWait(ctx, compTx); err != nil {
		t.Fatalf("driver completeSegment: %v", err)
	}

	// Attacker tries to impersonate passenger to rate driver.
	atkNonce, _ = cc.PendingNonce(ctx, attacker.Address)
	forgedRate, _, _ := chain.SignRateDriver(attacker, chain.DefaultChainID, atkNonce, addrs.ReputationAddr(), itinID, big.NewInt(0), 1, "Sabotage")
	if _, err := cc.SendRawTxAndWait(ctx, forgedRate); err == nil {
		t.Fatalf("expected forged rateDriver by attacker to revert")
	}

	// Legitimate passenger rates driver once.
	paxNonce++
	rate1, _, _ := chain.SignRateDriver(passenger, chain.DefaultChainID, paxNonce, addrs.ReputationAddr(), itinID, big.NewInt(0), 5, "Great")
	if _, err := cc.SendRawTxAndWait(ctx, rate1); err != nil {
		t.Fatalf("passenger rateDriver: %v", err)
	}

	// Duplicate rating on the same segment must revert.
	paxNonce++
	rate2, _, _ := chain.SignRateDriver(passenger, chain.DefaultChainID, paxNonce, addrs.ReputationAddr(), itinID, big.NewInt(0), 1, "Duplicate")
	if _, err := cc.SendRawTxAndWait(ctx, rate2); err == nil {
		t.Fatalf("expected duplicate rateDriver to revert")
	}

	sum, err := cc.GetReputationSummary(ctx, driver.Address)
	if err != nil {
		t.Fatalf("GetReputationSummary: %v", err)
	}
	if sum.TotalRatings.Int64() != 1 || sum.ScoreSum.Int64() != 5 {
		t.Fatalf("unexpected reputation summary after attacks: total=%v sum=%v", sum.TotalRatings, sum.ScoreSum)
	}
}

func TestSecurityCompanyMigrationPreservesReputation(t *testing.T) {
	probeBesuOrSkip(t, "http://localhost:8545")

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	deployer, _ := chain.NewRandomWallet()
	addrs, err := chain.DeployAll(ctx, "http://localhost:8545", deployer, chain.DefaultChainID)
	if err != nil {
		t.Fatalf("DeployAll: %v", err)
	}
	ccA, err := chain.Dial(ctx, "http://localhost:8545", addrs)
	if err != nil {
		t.Fatalf("Dial besu-a: %v", err)
	}
	defer ccA.Close()

	ccC, err := chain.Dial(ctx, "http://localhost:8549", addrs)
	if err != nil {
		t.Fatalf("Dial besu-c: %v", err)
	}
	defer ccC.Close()

	passenger, _ := chain.NewRandomWallet()
	driver, _ := chain.NewRandomWallet()
	newWallet, _ := chain.NewRandomWallet()

	if _, err := ccA.MintTokens(ctx, deployer, passenger.Address, big.NewInt(5000)); err != nil {
		t.Fatalf("MintTokens: %v", err)
	}

	cpfHash := chain.IdentityHash(fmt.Sprintf("driver-cpf-%d", time.Now().UnixNano()))
	drvNonce, _ := ccA.PendingNonce(ctx, driver.Address)
	regTx, _, _ := chain.SignRegisterIdentity(driver, chain.DefaultChainID, drvNonce, addrs.IdentityAddr(), cpfHash, "empresa-a", 2)
	if _, err := ccA.SendRawTxAndWait(ctx, regTx); err != nil {
		t.Fatalf("register driver on empresa-a: %v", err)
	}

	// Complete a ride and give the driver a low rating (2/5).
	paxNonce, _ := ccA.PendingNonce(ctx, passenger.Address)
	appTx, _, _ := chain.SignApproveToken(passenger, chain.DefaultChainID, paxNonce, addrs.TokenAddr(), addrs.EscrowAddr(), big.NewInt(2000))
	if _, err := ccA.SendRawTxAndWait(ctx, appTx); err != nil {
		t.Fatalf("approve: %v", err)
	}

	itinID := chain.UUIDToBytes32(uuid.New())
	segID := chain.UUIDToBytes32(uuid.New())
	paxNonce++
	createTx, _, _ := chain.SignCreateItinerary(passenger, chain.DefaultChainID, paxNonce, addrs.EscrowAddr(), itinID, []bindings.VaiJuntoEscrowSegmentInput{
		{SegmentId: segID, Driver: driver.Address, PriceCents: big.NewInt(2000), DepartureAt: big.NewInt(time.Now().Add(2 * time.Hour).Unix())},
	})
	if _, err := ccA.SendRawTxAndWait(ctx, createTx); err != nil {
		t.Fatalf("createItinerary: %v", err)
	}

	drvNonce++
	compTx, _, _ := chain.SignCompleteSegment(driver, chain.DefaultChainID, drvNonce, addrs.EscrowAddr(), itinID, big.NewInt(0))
	if _, err := ccA.SendRawTxAndWait(ctx, compTx); err != nil {
		t.Fatalf("completeSegment: %v", err)
	}

	paxNonce++
	rateTx, _, _ := chain.SignRateDriver(passenger, chain.DefaultChainID, paxNonce, addrs.ReputationAddr(), itinID, big.NewInt(0), 2, "Atrasou")
	if _, err := ccA.SendRawTxAndWait(ctx, rateTx); err != nil {
		t.Fatalf("rateDriver: %v", err)
	}

	// Sybil attempt: trying to register a fresh wallet with the same CPF at empresa-c must revert.
	newNonce, _ := ccA.PendingNonce(ctx, newWallet.Address)
	sybilTx, _, _ := chain.SignRegisterIdentity(newWallet, chain.DefaultChainID, newNonce, addrs.IdentityAddr(), cpfHash, "empresa-c", 2)
	if _, err := ccA.SendRawTxAndWait(ctx, sybilTx); err == nil {
		t.Fatalf("expected duplicate identityHash registration on new wallet to revert")
	}

	// Legitimate company migration preserves wallet and reputation history across nodes.
	drvNonce++
	updTx, _, _ := chain.SignUpdateCompany(driver, chain.DefaultChainID, drvNonce, addrs.IdentityAddr(), "empresa-c")
	if _, err := ccA.SendRawTxAndWait(ctx, updTx); err != nil {
		t.Fatalf("updateCompany: %v", err)
	}

	resolved, err := ccC.ResolveWallet(ctx, cpfHash)
	if err != nil || resolved != driver.Address {
		t.Fatalf("expected ResolveWallet on besu-c = %s, got %s (err=%v)", driver.Address.Hex(), resolved.Hex(), err)
	}
	ident, err := ccC.GetIdentity(ctx, driver.Address)
	if err != nil || ident.CompanyId != "empresa-c" {
		t.Fatalf("expected CompanyId empresa-c on besu-c, got %q (err=%v)", ident.CompanyId, err)
	}
	sum, err := ccC.GetReputationSummary(ctx, driver.Address)
	if err != nil || sum.TotalRatings.Int64() != 1 || sum.ScoreSum.Int64() != 2 {
		t.Fatalf("expected preserved reputation (1 rating, sum 2) on besu-c, got total=%v sum=%v (err=%v)", sum.TotalRatings, sum.ScoreSum, err)
	}
}
