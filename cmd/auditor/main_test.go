package main

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/google/uuid"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
)

func TestParseItineraryID(t *testing.T) {
	u := uuid.New()
	gotUUID, err := parseItineraryID(u.String())
	if err != nil {
		t.Fatalf("parseItineraryID(uuid) error = %v", err)
	}
	want := chain.UUIDToBytes32(u)
	if gotUUID != want {
		t.Fatalf("got %x, want %x", gotUUID, want)
	}

	hexStr := fmt.Sprintf("0x%x", want)
	gotHex, err := parseItineraryID(hexStr)
	if err != nil {
		t.Fatalf("parseItineraryID(hex) error = %v", err)
	}
	if gotHex != want {
		t.Fatalf("got %x, want %x", gotHex, want)
	}

	if _, err := parseItineraryID(""); err == nil {
		t.Fatalf("expected error for empty itinerary id")
	}
	if _, err := parseItineraryID("0x1234"); err == nil {
		t.Fatalf("expected error for short hex itinerary id")
	}
	if _, err := parseItineraryID("not-an-id"); err == nil {
		t.Fatalf("expected error for invalid itinerary id")
	}
}

func TestAuditorIndependentFromCompanyServers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	besuA := "http://localhost:8545"
	besuC := "http://localhost:8549"

	probeCtx, probeCancel := context.WithTimeout(ctx, 2*time.Second)
	ethProbe, err := ethclient.DialContext(probeCtx, besuA)
	if err != nil {
		probeCancel()
		t.Skipf("Besu node A (%s) unavailable: %v", besuA, err)
	}
	if _, err := ethProbe.BlockNumber(probeCtx); err != nil {
		ethProbe.Close()
		probeCancel()
		t.Skipf("Besu node A (%s) unreachable: %v", besuA, err)
	}
	ethProbe.Close()
	probeCancel()

	deployer, err := chain.NewRandomWallet()
	if err != nil {
		t.Fatalf("NewRandomWallet(deployer): %v", err)
	}
	passenger, err := chain.NewRandomWallet()
	if err != nil {
		t.Fatalf("NewRandomWallet(passenger): %v", err)
	}
	driver, err := chain.NewRandomWallet()
	if err != nil {
		t.Fatalf("NewRandomWallet(driver): %v", err)
	}
	company, err := chain.NewRandomWallet()
	if err != nil {
		t.Fatalf("NewRandomWallet(company): %v", err)
	}

	addrs, err := chain.DeployAll(ctx, besuA, deployer, chain.DefaultChainID)
	if err != nil {
		t.Fatalf("DeployAll: %v", err)
	}

	cc, err := chain.Dial(ctx, besuA, addrs)
	if err != nil {
		t.Fatalf("chain.Dial: %v", err)
	}
	defer cc.Close()

	// 1. Mint 10000 cents to passenger.
	if _, err := cc.MintTokens(ctx, deployer, passenger.Address, big.NewInt(10000)); err != nil {
		t.Fatalf("MintTokens: %v", err)
	}

	// 2. Register passenger and driver identities.
	paxCPF := fmt.Sprintf("pax-%d", time.Now().UnixNano())
	drvCPF := fmt.Sprintf("drv-%d", time.Now().UnixNano())

	paxNonce, err := cc.PendingNonce(ctx, passenger.Address)
	if err != nil {
		t.Fatalf("PendingNonce(passenger): %v", err)
	}
	regPaxTx, _, err := chain.SignRegisterIdentity(passenger, chain.DefaultChainID, paxNonce, addrs.IdentityAddr(), chain.IdentityHash(paxCPF), "empresa-a", 1)
	if err != nil {
		t.Fatalf("SignRegisterIdentity(passenger): %v", err)
	}
	if _, err := cc.SendRawTxAndWait(ctx, regPaxTx); err != nil {
		t.Fatalf("SendRawTxAndWait(regPax): %v", err)
	}

	drvNonce, err := cc.PendingNonce(ctx, driver.Address)
	if err != nil {
		t.Fatalf("PendingNonce(driver): %v", err)
	}
	regDrvTx, _, err := chain.SignRegisterIdentity(driver, chain.DefaultChainID, drvNonce, addrs.IdentityAddr(), chain.IdentityHash(drvCPF), "empresa-b", 2)
	if err != nil {
		t.Fatalf("SignRegisterIdentity(driver): %v", err)
	}
	if _, err := cc.SendRawTxAndWait(ctx, regDrvTx); err != nil {
		t.Fatalf("SendRawTxAndWait(regDrv): %v", err)
	}

	// 3. Passenger approves Escrow and creates a 1-segment itinerary (2500 cents).
	itinUUID := uuid.New()
	itinBytes := chain.UUIDToBytes32(itinUUID)
	segBytes := chain.UUIDToBytes32(uuid.New())
	price := big.NewInt(2500)

	paxNonce++
	approveTx, _, err := chain.SignApproveToken(passenger, chain.DefaultChainID, paxNonce, addrs.TokenAddr(), addrs.EscrowAddr(), price)
	if err != nil {
		t.Fatalf("SignApproveToken: %v", err)
	}
	if _, err := cc.SendRawTxAndWait(ctx, approveTx); err != nil {
		t.Fatalf("SendRawTxAndWait(approve): %v", err)
	}

	paxNonce++
	createTx, _, err := chain.SignCreateItinerary(passenger, chain.DefaultChainID, paxNonce, addrs.EscrowAddr(), itinBytes, []bindings.VaiJuntoEscrowSegmentInput{
		{
			SegmentId:   segBytes,
			Driver:      driver.Address,
			Company:     company.Address,
			PriceCents:  price,
			DepartureAt: big.NewInt(time.Now().Add(2 * time.Hour).Unix()),
		},
	})
	if err != nil {
		t.Fatalf("SignCreateItinerary: %v", err)
	}
	if _, err := cc.SendRawTxAndWait(ctx, createTx); err != nil {
		t.Fatalf("SendRawTxAndWait(createItinerary): %v", err)
	}

	// 4. Driver completes the segment, settling the itinerary.
	drvNonce++
	compTx, _, err := chain.SignCompleteSegment(driver, chain.DefaultChainID, drvNonce, addrs.EscrowAddr(), itinBytes, big.NewInt(0))
	if err != nil {
		t.Fatalf("SignCompleteSegment: %v", err)
	}
	if _, err := cc.SendRawTxAndWait(ctx, compTx); err != nil {
		t.Fatalf("SendRawTxAndWait(completeSegment): %v", err)
	}

	// 5. Passenger rates driver 5 stars.
	paxNonce++
	rateTx, _, err := chain.SignRateDriver(passenger, chain.DefaultChainID, paxNonce, addrs.ReputationAddr(), itinBytes, big.NewInt(0), 5, "Excelente viagem")
	if err != nil {
		t.Fatalf("SignRateDriver: %v", err)
	}
	if _, err := cc.SendRawTxAndWait(ctx, rateTx); err != nil {
		t.Fatalf("SendRawTxAndWait(rateDriver): %v", err)
	}

	// 6. Query besu-c directly with auditor functions (zero company servers involved).
	var statusBuf bytes.Buffer
	if err := runStatus(ctx, &statusBuf, besuC, addrs); err != nil {
		t.Fatalf("runStatus(besu-c): %v", err)
	}
	statusOut := statusBuf.String()
	for _, want := range []string{besuC, "13370", addrs.Escrow, "10000 cents"} {
		if !strings.Contains(statusOut, want) {
			t.Fatalf("status output missing %q:\n%s", want, statusOut)
		}
	}

	var drvBuf bytes.Buffer
	if err := runUser(ctx, &drvBuf, besuC, addrs, "", drvCPF); err != nil {
		t.Fatalf("runUser(driver via identity): %v", err)
	}
	drvOut := drvBuf.String()
	for _, want := range []string{driver.Address.Hex(), "2500 cents", "DRIVER", "5.00 / 5.00", "Excelente viagem", "[Token Transfers: 1]"} {
		if !strings.Contains(drvOut, want) {
			t.Fatalf("driver user report missing %q:\n%s", want, drvOut)
		}
	}

	var paxBuf bytes.Buffer
	if err := runUser(ctx, &paxBuf, besuC, addrs, passenger.Address.Hex(), ""); err != nil {
		t.Fatalf("runUser(passenger via wallet): %v", err)
	}
	paxOut := paxBuf.String()
	for _, want := range []string{passenger.Address.Hex(), "7500 cents", "PASSENGER", "[Token Transfers: 2]"} {
		if !strings.Contains(paxOut, want) {
			t.Fatalf("passenger user report missing %q:\n%s", want, paxOut)
		}
	}

	var itinBuf bytes.Buffer
	if err := runItinerary(ctx, &itinBuf, besuC, addrs, itinUUID.String()); err != nil {
		t.Fatalf("runItinerary: %v", err)
	}
	itinOut := itinBuf.String()
	for _, want := range []string{"SETTLED", passenger.Address.Hex(), "2500 cents", "1 / 1", "COMPLETED", "ItineraryCreated", "SegmentCompleted", "ItinerarySettled"} {
		if !strings.Contains(itinOut, want) {
			t.Fatalf("itinerary report missing %q:\n%s", want, itinOut)
		}
	}
}
