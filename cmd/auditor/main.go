package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/google/uuid"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "auditor: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	defaultRPC := envOrDefault("VAIJUNTO_CHAIN_RPC", "http://localhost:8545")
	defaultContracts := envOrDefault("VAIJUNTO_CONTRACTS_FILE", "blockchain/contracts.json")

	rootFlags := flag.NewFlagSet("auditor", flag.ContinueOnError)
	rootFlags.SetOutput(stderr)
	rpcURL := rootFlags.String("rpc", defaultRPC, "Besu JSON-RPC endpoint URL")
	contractsFile := rootFlags.String("contracts-file", defaultContracts, "Path to deployed contracts.json")
	if err := rootFlags.Parse(args); err != nil {
		return err
	}

	rest := rootFlags.Args()
	if len(rest) == 0 {
		printUsage(stderr)
		return errors.New("missing subcommand (expected: status, user, itinerary)")
	}

	addrs, err := chain.LoadAddresses(*contractsFile)
	if err != nil {
		return fmt.Errorf("load contracts file %q: %w", *contractsFile, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	subcmd := rest[0]
	subargs := rest[1:]

	switch subcmd {
	case "status":
		fs := flag.NewFlagSet("status", flag.ContinueOnError)
		fs.SetOutput(stderr)
		if err := fs.Parse(subargs); err != nil {
			return err
		}
		return runStatus(ctx, stdout, *rpcURL, addrs)

	case "user":
		fs := flag.NewFlagSet("user", flag.ContinueOnError)
		fs.SetOutput(stderr)
		wallet := fs.String("wallet", "", "User EVM wallet address (0x...)")
		identity := fs.String("identity", "", "User identity identifier (CPF/ID) to resolve on-chain")
		if err := fs.Parse(subargs); err != nil {
			return err
		}
		return runUser(ctx, stdout, *rpcURL, addrs, *wallet, *identity)

	case "itinerary":
		fs := flag.NewFlagSet("itinerary", flag.ContinueOnError)
		fs.SetOutput(stderr)
		id := fs.String("id", "", "Itinerary UUID or 0x-prefixed bytes32")
		if err := fs.Parse(subargs); err != nil {
			return err
		}
		return runItinerary(ctx, stdout, *rpcURL, addrs, *id)

	default:
		printUsage(stderr)
		return fmt.Errorf("unknown subcommand %q", subcmd)
	}
}

// runStatus queries block metadata, contract addresses, and total VJT token supply directly from Besu.
func runStatus(ctx context.Context, out io.Writer, rpcURL string, addrs chain.Addresses) error {
	eth, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return fmt.Errorf("dial ethclient: %w", err)
	}
	defer eth.Close()

	cc, err := chain.Dial(ctx, rpcURL, addrs)
	if err != nil {
		return fmt.Errorf("dial chain client: %w", err)
	}
	defer cc.Close()

	chainID, err := eth.ChainID(ctx)
	if err != nil {
		return fmt.Errorf("query chain id: %w", err)
	}
	blockNum, err := eth.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("query block number: %w", err)
	}
	block, err := eth.BlockByNumber(ctx, new(big.Int).SetUint64(blockNum))
	if err != nil {
		return fmt.Errorf("query latest block: %w", err)
	}
	supply, err := cc.Token.TotalSupply(&bind.CallOpts{Context: ctx})
	if err != nil {
		return fmt.Errorf("query token totalSupply: %w", err)
	}

	fmt.Fprintf(out, "=== AUDITOR STATUS (Independent Besu JSON-RPC) ===\n")
	fmt.Fprintf(out, "RPC Endpoint:        %s\n", rpcURL)
	fmt.Fprintf(out, "Chain ID:            %s\n", chainID.String())
	fmt.Fprintf(out, "Latest Block:        %d\n", blockNum)
	fmt.Fprintf(out, "Latest Block Hash:   %s\n", block.Hash().Hex())
	fmt.Fprintf(out, "Latest Block Time:   %s\n", time.Unix(int64(block.Time()), 0).UTC().Format(time.RFC3339))
	fmt.Fprintf(out, "Token Contract:      %s\n", addrs.Token)
	fmt.Fprintf(out, "Identity Contract:   %s\n", addrs.Identity)
	fmt.Fprintf(out, "Reputation Contract: %s\n", addrs.Reputation)
	fmt.Fprintf(out, "Escrow Contract:     %s\n", addrs.Escrow)
	fmt.Fprintf(out, "Token Total Supply:  %s\n", formatCents(supply))
	return nil
}

// runUser audits a wallet or identity directly from on-chain state and token transfer logs.
func runUser(ctx context.Context, out io.Writer, rpcURL string, addrs chain.Addresses, walletHex, identityRaw string) error {
	cc, err := chain.Dial(ctx, rpcURL, addrs)
	if err != nil {
		return fmt.Errorf("dial chain client: %w", err)
	}
	defer cc.Close()

	var addr common.Address
	switch {
	case strings.TrimSpace(walletHex) != "":
		trimmed := strings.TrimSpace(walletHex)
		if !common.IsHexAddress(trimmed) {
			return fmt.Errorf("invalid wallet address %q", walletHex)
		}
		addr = common.HexToAddress(trimmed)
	case strings.TrimSpace(identityRaw) != "":
		trimmed := strings.TrimSpace(identityRaw)
		idHash := chain.IdentityHash(trimmed)
		resolved, err := cc.ResolveWallet(ctx, idHash)
		if err != nil {
			return fmt.Errorf("resolve identity %q: %w", trimmed, err)
		}
		if resolved == (common.Address{}) {
			return fmt.Errorf("identity %q is not registered on-chain", trimmed)
		}
		addr = resolved
	default:
		return errors.New("user requires -wallet or -identity")
	}

	balance, err := cc.BalanceOf(ctx, addr)
	if err != nil {
		return fmt.Errorf("query balance: %w", err)
	}
	ident, err := cc.GetIdentity(ctx, addr)
	if err != nil {
		return fmt.Errorf("query identity: %w", err)
	}
	summary, err := cc.GetReputationSummary(ctx, addr)
	if err != nil {
		return fmt.Errorf("query reputation summary: %w", err)
	}
	records, err := cc.GetReputationRecords(ctx, addr)
	if err != nil {
		return fmt.Errorf("query reputation records: %w", err)
	}
	transfers, err := collectUserTransfers(ctx, cc, addr)
	if err != nil {
		return fmt.Errorf("query token transfers: %w", err)
	}

	fmt.Fprintf(out, "=== AUDITOR USER REPORT ===\n")
	fmt.Fprintf(out, "RPC Endpoint: %s\n", rpcURL)
	if strings.TrimSpace(identityRaw) != "" {
		fmt.Fprintf(out, "Queried ID:   %s\n", strings.TrimSpace(identityRaw))
	}
	fmt.Fprintf(out, "Wallet:       %s\n", addr.Hex())
	fmt.Fprintf(out, "VJT Balance:  %s\n", formatCents(balance))

	fmt.Fprintf(out, "\n[Identity]\n")
	if !ident.Active && ident.RegisteredAt.Sign() == 0 {
		fmt.Fprintf(out, "Registered:   no\n")
	} else {
		fmt.Fprintf(out, "Registered:   yes (active=%v)\n", ident.Active)
		fmt.Fprintf(out, "IdentityHash: 0x%x\n", ident.IdentityHash)
		fmt.Fprintf(out, "Company ID:   %s\n", ident.CompanyId)
		fmt.Fprintf(out, "Role:         %s\n", roleName(ident.Role))
		fmt.Fprintf(out, "RegisteredAt: %s\n", formatTimestamp(ident.RegisteredAt))
	}

	fmt.Fprintf(out, "\n[Reputation Summary]\n")
	avgStr := "n/a"
	if summary.TotalRatings.Sign() > 0 {
		avg := float64(summary.ScoreSum.Uint64()) / float64(summary.TotalRatings.Uint64())
		avgStr = fmt.Sprintf("%.2f / 5.00", avg)
	}
	fmt.Fprintf(out, "Average Score:  %s (%s ratings)\n", avgStr, summary.TotalRatings.String())
	fmt.Fprintf(out, "No-Shows:       %s\n", summary.NoShowCount.String())
	fmt.Fprintf(out, "Late Cancels:   %s\n", summary.LateCancelledCount.String())
	fmt.Fprintf(out, "Complaints:     %s\n", summary.ComplaintCount.String())
	fmt.Fprintf(out, "Driver Cancels: %s\n", summary.DriverCancelledCount.String())

	fmt.Fprintf(out, "\n[Reputation Records: %d]\n", len(records))
	for _, r := range records {
		fmt.Fprintf(out, "- #%s [%s] score=%d author=%s itin=0x%x seg=%s at=%s comment=%q\n",
			r.Id.String(), recordTypeName(r.RecordType), r.Score, r.Author.Hex(), r.ItineraryId, r.SegmentIndex.String(), formatTimestamp(r.Timestamp), r.Comment)
	}

	fmt.Fprintf(out, "\n[Token Transfers: %d]\n", len(transfers))
	for _, tr := range transfers {
		dir := "OUT"
		if tr.To == addr && tr.From == addr {
			dir = "SELF"
		} else if tr.To == addr {
			dir = "IN"
		}
		fmt.Fprintf(out, "- block=%d tx=%s [%s] %s -> %s amount=%s\n",
			tr.Raw.BlockNumber, tr.Raw.TxHash.Hex(), dir, tr.From.Hex(), tr.To.Hex(), formatCents(tr.Value))
	}
	return nil
}

// runItinerary audits an escrow itinerary, its segments, and its full chronological event trail.
func runItinerary(ctx context.Context, out io.Writer, rpcURL string, addrs chain.Addresses, idRaw string) error {
	itinID, err := parseItineraryID(idRaw)
	if err != nil {
		return err
	}

	cc, err := chain.Dial(ctx, rpcURL, addrs)
	if err != nil {
		return fmt.Errorf("dial chain client: %w", err)
	}
	defer cc.Close()

	itin, err := cc.GetItinerary(ctx, itinID)
	if err != nil {
		return fmt.Errorf("query itinerary: %w", err)
	}
	if itin.Status == 0 && itin.Passenger == (common.Address{}) {
		return fmt.Errorf("itinerary 0x%x not found on-chain", itinID)
	}

	segments, err := cc.GetSegments(ctx, itinID)
	if err != nil {
		return fmt.Errorf("query segments: %w", err)
	}
	events, err := collectEscrowEvents(ctx, cc, itinID)
	if err != nil {
		return fmt.Errorf("query escrow events: %w", err)
	}

	fmt.Fprintf(out, "=== AUDITOR ITINERARY REPORT ===\n")
	fmt.Fprintf(out, "RPC Endpoint:       %s\n", rpcURL)
	fmt.Fprintf(out, "Itinerary ID:       0x%x\n", itinID)
	fmt.Fprintf(out, "Status:             %s\n", itineraryStatusName(itin.Status))
	fmt.Fprintf(out, "Passenger:          %s\n", itin.Passenger.Hex())
	fmt.Fprintf(out, "Total Escrowed:     %s\n", formatCents(itin.TotalAmount))
	fmt.Fprintf(out, "Segments Progress:  %s / %s\n", itin.CompletedSegments.String(), itin.SegmentCount.String())
	fmt.Fprintf(out, "Earliest Departure: %s\n", formatTimestamp(itin.EarliestDeparture))
	fmt.Fprintf(out, "Created At:         %s\n", formatTimestamp(itin.CreatedAt))

	fmt.Fprintf(out, "\n[Segments: %d]\n", len(segments))
	for i, seg := range segments {
		fmt.Fprintf(out, "- [%d] segId=0x%x status=%s driver=%s company=%s price=%s departure=%s completed=%s\n",
			i, seg.SegmentId, segmentStatusName(seg.Status), seg.Driver.Hex(), seg.Company.Hex(),
			formatCents(seg.PriceCents), formatTimestamp(seg.DepartureAt), formatTimestamp(seg.CompletedAt))
	}

	fmt.Fprintf(out, "\n[Escrow Event Trail: %d]\n", len(events))
	for _, ev := range events {
		fmt.Fprintf(out, "- block=%d tx=%s %s\n", ev.blockNumber, ev.txHash, ev.summary)
	}
	return nil
}

type logKey struct {
	txHash   common.Hash
	logIndex uint
}

func collectUserTransfers(ctx context.Context, cc *chain.Client, addr common.Address) ([]*bindings.VaiJuntoTokenTransfer, error) {
	opts := &bind.FilterOpts{Start: 0, Context: ctx}
	seen := make(map[logKey]struct{})
	var out []*bindings.VaiJuntoTokenTransfer

	collect := func(fromList, toList []common.Address) error {
		it, err := cc.Token.FilterTransfer(opts, fromList, toList)
		if err != nil {
			return err
		}
		defer it.Close()
		for it.Next() {
			ev := it.Event
			key := logKey{txHash: ev.Raw.TxHash, logIndex: ev.Raw.Index}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, ev)
		}
		return it.Error()
	}

	if err := collect([]common.Address{addr}, nil); err != nil {
		return nil, err
	}
	if err := collect(nil, []common.Address{addr}); err != nil {
		return nil, err
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Raw.BlockNumber != out[j].Raw.BlockNumber {
			return out[i].Raw.BlockNumber < out[j].Raw.BlockNumber
		}
		if out[i].Raw.TxIndex != out[j].Raw.TxIndex {
			return out[i].Raw.TxIndex < out[j].Raw.TxIndex
		}
		return out[i].Raw.Index < out[j].Raw.Index
	})
	return out, nil
}

type escrowEvent struct {
	blockNumber uint64
	txIndex     uint
	logIndex    uint
	txHash      string
	summary     string
}

func collectEscrowEvents(ctx context.Context, cc *chain.Client, itinID [32]byte) ([]escrowEvent, error) {
	opts := &bind.FilterOpts{Start: 0, Context: ctx}
	ids := [][32]byte{itinID}
	var events []escrowEvent

	createdIt, err := cc.Escrow.FilterItineraryCreated(opts, ids, nil)
	if err != nil {
		return nil, err
	}
	defer createdIt.Close()
	for createdIt.Next() {
		ev := createdIt.Event
		events = append(events, escrowEvent{
			blockNumber: ev.Raw.BlockNumber,
			txIndex:     ev.Raw.TxIndex,
			logIndex:    ev.Raw.Index,
			txHash:      ev.Raw.TxHash.Hex(),
			summary:     fmt.Sprintf("ItineraryCreated passenger=%s total=%s segments=%s", ev.Passenger.Hex(), formatCents(ev.TotalAmount), ev.SegmentCount.String()),
		})
	}
	if err := createdIt.Error(); err != nil {
		return nil, err
	}

	segIt, err := cc.Escrow.FilterSegmentCompleted(opts, ids, nil, nil)
	if err != nil {
		return nil, err
	}
	defer segIt.Close()
	for segIt.Next() {
		ev := segIt.Event
		events = append(events, escrowEvent{
			blockNumber: ev.Raw.BlockNumber,
			txIndex:     ev.Raw.TxIndex,
			logIndex:    ev.Raw.Index,
			txHash:      ev.Raw.TxHash.Hex(),
			summary:     fmt.Sprintf("SegmentCompleted seg=%s driver=%s completedAt=%s", ev.SegmentIndex.String(), ev.Driver.Hex(), formatTimestamp(ev.CompletedAt)),
		})
	}
	if err := segIt.Error(); err != nil {
		return nil, err
	}

	settledIt, err := cc.Escrow.FilterItinerarySettled(opts, ids)
	if err != nil {
		return nil, err
	}
	defer settledIt.Close()
	for settledIt.Next() {
		ev := settledIt.Event
		events = append(events, escrowEvent{
			blockNumber: ev.Raw.BlockNumber,
			txIndex:     ev.Raw.TxIndex,
			logIndex:    ev.Raw.Index,
			txHash:      ev.Raw.TxHash.Hex(),
			summary:     fmt.Sprintf("ItinerarySettled total=%s", formatCents(ev.TotalAmount)),
		})
	}
	if err := settledIt.Error(); err != nil {
		return nil, err
	}

	cancelPaxIt, err := cc.Escrow.FilterItineraryCancelledByPassenger(opts, ids, nil)
	if err != nil {
		return nil, err
	}
	defer cancelPaxIt.Close()
	for cancelPaxIt.Next() {
		ev := cancelPaxIt.Event
		events = append(events, escrowEvent{
			blockNumber: ev.Raw.BlockNumber,
			txIndex:     ev.Raw.TxIndex,
			logIndex:    ev.Raw.Index,
			txHash:      ev.Raw.TxHash.Hex(),
			summary:     fmt.Sprintf("ItineraryCancelledByPassenger passenger=%s refunded=%s retained=%s", ev.Passenger.Hex(), formatCents(ev.RefundedAmount), formatCents(ev.RetainedAmount)),
		})
	}
	if err := cancelPaxIt.Error(); err != nil {
		return nil, err
	}

	cancelDrvIt, err := cc.Escrow.FilterItineraryCancelledByDriver(opts, ids, nil, nil)
	if err != nil {
		return nil, err
	}
	defer cancelDrvIt.Close()
	for cancelDrvIt.Next() {
		ev := cancelDrvIt.Event
		events = append(events, escrowEvent{
			blockNumber: ev.Raw.BlockNumber,
			txIndex:     ev.Raw.TxIndex,
			logIndex:    ev.Raw.Index,
			txHash:      ev.Raw.TxHash.Hex(),
			summary:     fmt.Sprintf("ItineraryCancelledByDriver seg=%s driver=%s refunded=%s", ev.SegmentIndex.String(), ev.Driver.Hex(), formatCents(ev.RefundedAmount)),
		})
	}
	if err := cancelDrvIt.Error(); err != nil {
		return nil, err
	}

	noShowIt, err := cc.Escrow.FilterNoShowReported(opts, ids, nil, nil)
	if err != nil {
		return nil, err
	}
	defer noShowIt.Close()
	for noShowIt.Next() {
		ev := noShowIt.Event
		events = append(events, escrowEvent{
			blockNumber: ev.Raw.BlockNumber,
			txIndex:     ev.Raw.TxIndex,
			logIndex:    ev.Raw.Index,
			txHash:      ev.Raw.TxHash.Hex(),
			summary:     fmt.Sprintf("NoShowReported seg=%s driver=%s driverPaid=%s passengerRefunded=%s", ev.SegmentIndex.String(), ev.Driver.Hex(), formatCents(ev.DriverPaid), formatCents(ev.PassengerRefunded)),
		})
	}
	if err := noShowIt.Error(); err != nil {
		return nil, err
	}

	sort.Slice(events, func(i, j int) bool {
		if events[i].blockNumber != events[j].blockNumber {
			return events[i].blockNumber < events[j].blockNumber
		}
		if events[i].txIndex != events[j].txIndex {
			return events[i].txIndex < events[j].txIndex
		}
		return events[i].logIndex < events[j].logIndex
	})
	return events, nil
}

// parseItineraryID parses either a UUID string or a 0x-prefixed 32-byte hex ID into [32]byte.
func parseItineraryID(raw string) ([32]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return [32]byte{}, errors.New("itinerary requires -id")
	}
	if u, err := uuid.Parse(trimmed); err == nil {
		return chain.UUIDToBytes32(u), nil
	}
	if strings.HasPrefix(trimmed, "0x") || strings.HasPrefix(trimmed, "0X") {
		decoded, err := hex.DecodeString(trimmed[2:])
		if err != nil {
			return [32]byte{}, fmt.Errorf("invalid hex itinerary id %q: %w", raw, err)
		}
		if len(decoded) != 32 {
			return [32]byte{}, fmt.Errorf("hex itinerary id must be 32 bytes, got %d", len(decoded))
		}
		var out [32]byte
		copy(out[:], decoded)
		return out, nil
	}
	return [32]byte{}, fmt.Errorf("invalid itinerary id %q (expected UUID or 0x-prefixed 32-byte hex)", raw)
}

func formatCents(v *big.Int) string {
	if v == nil {
		return "0 cents (R$ 0.00)"
	}
	cents := v.Int64()
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s cents (%sR$ %d.%02d)", v.String(), sign, cents/100, cents%100)
}

func formatTimestamp(ts *big.Int) string {
	if ts == nil || ts.Sign() <= 0 {
		return "none"
	}
	return time.Unix(ts.Int64(), 0).UTC().Format(time.RFC3339)
}

func roleName(r uint8) string {
	switch r {
	case 1:
		return "PASSENGER"
	case 2:
		return "DRIVER"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", r)
	}
}

func itineraryStatusName(s uint8) string {
	switch s {
	case 0:
		return "NONE"
	case 1:
		return "ACTIVE"
	case 2:
		return "SETTLED"
	case 3:
		return "CANCELLED_BY_PASSENGER"
	case 4:
		return "CANCELLED_BY_DRIVER"
	case 5:
		return "NO_SHOW"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", s)
	}
}

func segmentStatusName(s uint8) string {
	switch s {
	case 0:
		return "PENDING"
	case 1:
		return "COMPLETED"
	case 2:
		return "NO_SHOW"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", s)
	}
}

func recordTypeName(t uint8) string {
	switch t {
	case 0:
		return "PASSENGER_TO_DRIVER"
	case 1:
		return "DRIVER_TO_PASSENGER"
	case 2:
		return "NO_SHOW"
	case 3:
		return "LATE_CANCELLATION"
	case 4:
		return "COMPLAINT"
	case 5:
		return "DRIVER_CANCELLATION"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", t)
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: auditor [-rpc URL] [-contracts-file PATH] <subcommand> [flags]")
	fmt.Fprintln(w, "Subcommands:")
	fmt.Fprintln(w, "  status")
	fmt.Fprintln(w, "  user      -wallet <0x...> | -identity <id>")
	fmt.Fprintln(w, "  itinerary -id <uuid | 0xbytes32>")
}
