package chain

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/google/uuid"
)

func TestBesuThreeNodesEndToEnd(t *testing.T) {
	probeCtx, probeCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer probeCancel()
	probe, err := ethclient.DialContext(probeCtx, "http://localhost:8545")
	if err != nil {
		t.Skipf("Besu local indisponível em localhost:8545: %v", err)
	}
	if _, err := probe.ChainID(probeCtx); err != nil {
		probe.Close()
		t.Skipf("Besu local não respondeu ao ChainID: %v", err)
	}
	probe.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	deployer, _ := NewRandomWallet()
	passenger, _ := NewRandomWallet()
	driverA, _ := NewRandomWallet()
	driverB, _ := NewRandomWallet()
	otherWallet, _ := NewRandomWallet()

	addrs, err := DeployAll(ctx, "http://localhost:8545", deployer, DefaultChainID)
	if err != nil {
		t.Fatalf("DeployAll falhou: %v", err)
	}

	clientA, err := Dial(ctx, "http://localhost:8545", addrs)
	if err != nil {
		t.Fatalf("Dial besu-a: %v", err)
	}
	defer clientA.Close()

	clientB, err := Dial(ctx, "http://localhost:8547", addrs)
	if err != nil {
		t.Fatalf("Dial besu-b: %v", err)
	}
	defer clientB.Close()

	clientC, err := Dial(ctx, "http://localhost:8549", addrs)
	if err != nil {
		t.Fatalf("Dial besu-c: %v", err)
	}
	defer clientC.Close()

	// 1. Mint e sincronização entre besu-a e besu-c
	if _, err := clientA.MintTokens(ctx, deployer, passenger.Address, big.NewInt(15000)); err != nil {
		t.Fatalf("MintTokens falhou: %v", err)
	}
	if balC, err := clientC.BalanceOf(ctx, passenger.Address); err != nil || balC.Int64() != 15000 {
		t.Fatalf("saldo em besu-c esperado 15000, obteve %v (err=%v)", balC, err)
	}

	// 2. IdentityRegistry impede duplicação de identityHash em outra carteira
	idHash := IdentityHash("123.456.789-00")
	nDrvA, _ := clientA.PendingNonce(ctx, driverA.Address)
	regTx, _, err := SignRegisterIdentity(driverA, addrs.ChainID, nDrvA, addrs.IdentityAddr(), idHash, "empresa-a", 2)
	if err != nil {
		t.Fatalf("SignRegisterIdentity: %v", err)
	}
	if _, err := clientA.SendRawTxAndWait(ctx, regTx); err != nil {
		t.Fatalf("registro de identidade falhou: %v", err)
	}

	nOther, _ := clientB.PendingNonce(ctx, otherWallet.Address)
	dupRegTx, _, _ := SignRegisterIdentity(otherWallet, addrs.ChainID, nOther, addrs.IdentityAddr(), idHash, "empresa-b", 2)
	if _, err := clientB.SendRawTxAndWait(ctx, dupRegTx); err == nil {
		t.Fatalf("esperava reversão ao tentar registrar o mesmo identityHash em outra carteira")
	}

	// 3. Aprovação + criação do itinerário em escrow pelo próprio passageiro (não-custodial)
	nPax, _ := clientA.PendingNonce(ctx, passenger.Address)
	approveTx, _, _ := SignApproveToken(passenger, addrs.ChainID, nPax, addrs.TokenAddr(), addrs.EscrowAddr(), big.NewInt(100_000))
	if _, err := clientA.SendRawTxAndWait(ctx, approveTx); err != nil {
		t.Fatalf("approve falhou: %v", err)
	}

	dep := big.NewInt(time.Now().Add(48 * time.Hour).Unix())
	segs := []bindings.VaiJuntoEscrowSegmentInput{
		{
			SegmentId:   UUIDToBytes32(uuid.New()),
			Driver:      driverA.Address,
			Company:     common.HexToAddress("0x1111111111111111111111111111111111111111"),
			PriceCents:  big.NewInt(3500),
			DepartureAt: dep,
		},
		{
			SegmentId:   UUIDToBytes32(uuid.New()),
			Driver:      driverB.Address,
			Company:     common.HexToAddress("0x2222222222222222222222222222222222222222"),
			PriceCents:  big.NewInt(6500),
			DepartureAt: new(big.Int).Add(dep, big.NewInt(7200)),
		},
	}

	it1 := UUIDToBytes32(uuid.New())
	nPax++
	createTx1, _, _ := SignCreateItinerary(passenger, addrs.ChainID, nPax, addrs.EscrowAddr(), it1, segs)
	if _, err := clientA.SendRawTxAndWait(ctx, createTx1); err != nil {
		t.Fatalf("createItinerary 1 falhou: %v", err)
	}

	if balPax, _ := clientB.BalanceOf(ctx, passenger.Address); balPax.Int64() != 5000 {
		t.Fatalf("saldo do passageiro em besu-b esperado 5000, obteve %v", balPax)
	}
	if balEscrow, _ := clientB.BalanceOf(ctx, addrs.EscrowAddr()); balEscrow.Int64() != 10000 {
		t.Fatalf("saldo do escrow em besu-b esperado 10000, obteve %v", balEscrow)
	}

	// 4. Tentativa de gasto duplo com saldo insuficiente (5000 < 10000) deve reverter
	it2 := UUIDToBytes32(uuid.New())
	nPax++
	createTx2, _, _ := SignCreateItinerary(passenger, addrs.ChainID, nPax, addrs.EscrowAddr(), it2, segs)
	if _, err := clientB.SendRawTxAndWait(ctx, createTx2); err == nil {
		t.Fatalf("esperava reversão de gasto duplo ao criar 2o itinerário sem saldo")
	}

	// 5. Motorista A conclui trecho 0 -> saldos dos motoristas continuam 0
	nDrvA, _ = clientA.PendingNonce(ctx, driverA.Address)
	comp0Tx, _, _ := SignCompleteSegment(driverA, addrs.ChainID, nDrvA, addrs.EscrowAddr(), it1, big.NewInt(0))
	if _, err := clientA.SendRawTxAndWait(ctx, comp0Tx); err != nil {
		t.Fatalf("completeSegment 0 falhou: %v", err)
	}
	if bA, _ := clientC.BalanceOf(ctx, driverA.Address); bA.Int64() != 0 {
		t.Fatalf("driverA não deveria receber antes da conclusão do último trecho, obteve %v", bA)
	}

	// 6. Motorista B conclui trecho 1 -> liquidação atômica tudo-ou-nada vista em besu-c
	nDrvB, _ := clientB.PendingNonce(ctx, driverB.Address)
	comp1Tx, _, _ := SignCompleteSegment(driverB, addrs.ChainID, nDrvB, addrs.EscrowAddr(), it1, big.NewInt(1))
	if _, err := clientB.SendRawTxAndWait(ctx, comp1Tx); err != nil {
		t.Fatalf("completeSegment 1 falhou: %v", err)
	}
	bA, _ := clientC.BalanceOf(ctx, driverA.Address)
	bB, _ := clientC.BalanceOf(ctx, driverB.Address)
	bEsc, _ := clientC.BalanceOf(ctx, addrs.EscrowAddr())
	if bA.Int64() != 3500 || bB.Int64() != 6500 || bEsc.Int64() != 0 {
		t.Fatalf("liquidação incorreta em besu-c: driverA=%v driverB=%v escrow=%v", bA, bB, bEsc)
	}

	// 7. Reputação e denúncia on-chain verificadas no besu-c
	nPax, _ = clientA.PendingNonce(ctx, passenger.Address)
	rateTx, _, _ := SignRateDriver(passenger, addrs.ChainID, nPax, addrs.ReputationAddr(), it1, big.NewInt(0), 5, "Excelente!")
	if _, err := clientA.SendRawTxAndWait(ctx, rateTx); err != nil {
		t.Fatalf("rateDriver falhou: %v", err)
	}
	nPax++
	compTx, _, _ := SignFileComplaint(passenger, addrs.ChainID, nPax, addrs.ReputationAddr(), it1, big.NewInt(1), driverB.Address, "Atraso na saída")
	if _, err := clientA.SendRawTxAndWait(ctx, compTx); err != nil {
		t.Fatalf("fileComplaint falhou: %v", err)
	}

	sumA, err := clientC.GetReputationSummary(ctx, driverA.Address)
	if err != nil || sumA.TotalRatings.Int64() != 1 || sumA.ScoreSum.Int64() != 5 {
		t.Fatalf("reputação de driverA inesperada em besu-c: %+v (err=%v)", sumA, err)
	}
	sumB, err := clientC.GetReputationSummary(ctx, driverB.Address)
	if err != nil || sumB.ComplaintCount.Int64() != 1 {
		t.Fatalf("denúncia de driverB inesperada em besu-c: %+v (err=%v)", sumB, err)
	}
}
