package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/protocol"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
)

func DefaultWalletsDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".", ".vaijunto", "wallets")
	}
	return filepath.Join(home, ".vaijunto", "wallets")
}

func loadWalletForUser(walletsDir, identifier, expectedWalletAddr string) (*chain.Wallet, error) {
	key := strings.ToLower(strings.TrimSpace(identifier))
	if expectedWalletAddr != "" && key != "" {
		if det, err := chain.DeterministicWallet(key); err == nil {
			if strings.EqualFold(det.Address.Hex(), expectedWalletAddr) {
				return det, nil
			}
		}
	}
	if walletsDir == "" {
		walletsDir = DefaultWalletsDir()
	}
	return chain.LoadOrCreateWallet(walletsDir, key)
}

func fetchChainInfo(tcpClient *TCPClient, walletAddr string) (protocol.ChainInfoResponse, bool, error) {
	payload, _ := json.Marshal(protocol.GetChainInfoRequest{WalletAddress: walletAddr})
	resp, err := tcpClient.Send(protocol.Request{Action: protocol.ActionGetChainInfo, Payload: payload})
	if err != nil {
		return protocol.ChainInfoResponse{}, false, err
	}
	if resp.Success != "success" {
		return protocol.ChainInfoResponse{}, false, errors.New(resp.Message)
	}
	var info protocol.ChainInfoResponse
	if err := json.Unmarshal(resp.Payload, &info); err != nil {
		return protocol.ChainInfoResponse{}, false, err
	}
	return info, info.Enabled, nil
}

func submitSignedTx(tcpClient *TCPClient, signedHex string) (string, error) {
	payload, _ := json.Marshal(protocol.SubmitSignedTxRequest{SignedTx: signedHex})
	resp, err := tcpClient.Send(protocol.Request{Action: protocol.ActionSubmitSignedTx, Payload: payload})
	if err != nil {
		return "", err
	}
	if resp.Success != "success" {
		return "", errors.New(resp.Message)
	}
	var out protocol.SubmitSignedTxResponse
	_ = json.Unmarshal(resp.Payload, &out)
	return out.TxHash, nil
}

func signAndRegisterOnChain(tcpClient *TCPClient, w *chain.Wallet, idHashHex, companyID string, role models.UserRole) error {
	info, enabled, err := fetchChainInfo(tcpClient, w.Address.Hex())
	if err != nil || !enabled {
		return err
	}

	var idHash [32]byte
	copy(idHash[:], common.FromHex(idHashHex))
	if companyID == "" {
		companyID = "empresa-a"
	}
	var roleCode uint8 = 1
	if role == models.RoleDriver {
		roleCode = 2
	}

	regTx, _, err := chain.SignRegisterIdentity(w, info.ChainID, info.Nonce, common.HexToAddress(info.IdentityAddress), idHash, companyID, roleCode)
	if err != nil {
		return err
	}
	if _, err := submitSignedTx(tcpClient, regTx); err != nil {
		// Se o usuário já possui identidade global vinculada a este CPF (migração de empresa),
		// atualiza apenas a empresa mantendo a mesma carteira, saldo e histórico de reputação.
		freshInfo, fEnabled, fErr := fetchChainInfo(tcpClient, w.Address.Hex())
		if fErr == nil && fEnabled {
			updTx, _, uErr := chain.SignUpdateCompany(w, freshInfo.ChainID, freshInfo.Nonce, common.HexToAddress(freshInfo.IdentityAddress), companyID)
			if uErr == nil {
				if _, subErr := submitSignedTx(tcpClient, updTx); subErr == nil {
					return nil
				}
			}
		}
		return fmt.Errorf("registrar identidade na blockchain: %w", err)
	}

	maxApprove := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	appTx, _, err := chain.SignApproveToken(w, info.ChainID, info.Nonce+1, common.HexToAddress(info.TokenAddress), common.HexToAddress(info.EscrowAddress), maxApprove)
	if err != nil {
		return err
	}
	if _, err := submitSignedTx(tcpClient, appTx); err != nil {
		return fmt.Errorf("aprovar escrow na blockchain: %w", err)
	}
	return nil
}

func signCreateItineraryTx(tcpClient *TCPClient, reservationID uuid.UUID, itinerary protocol.ItineraryResponse) (string, error) {
	if tcpClient.Wallet == nil {
		return "", nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return "", err
	}

	segs := make([]bindings.VaiJuntoEscrowSegmentInput, 0, len(itinerary.Segments))
	for _, s := range itinerary.Segments {
		if !common.IsHexAddress(s.DriverWallet) {
			return "", fmt.Errorf("motorista %s sem carteira configurada na blockchain", s.DriverName)
		}
		segs = append(segs, bindings.VaiJuntoEscrowSegmentInput{
			SegmentId:   chain.UUIDToBytes32(s.SegmentID),
			Driver:      common.HexToAddress(s.DriverWallet),
			Company:     common.Address{},
			PriceCents:  big.NewInt(int64(s.PriceCents)),
			DepartureAt: big.NewInt(s.DepartureAt.Unix()),
		})
	}

	signed, _, err := chain.SignCreateItinerary(
		tcpClient.Wallet, info.ChainID, info.Nonce,
		common.HexToAddress(info.EscrowAddress),
		chain.UUIDToBytes32(reservationID), segs,
	)
	return signed, err
}

func signCancelReservationTx(tcpClient *TCPClient, reservationID uuid.UUID) (string, error) {
	if tcpClient.Wallet == nil {
		return "", nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return "", err
	}
	signed, _, err := chain.SignCancelByPassenger(
		tcpClient.Wallet, info.ChainID, info.Nonce,
		common.HexToAddress(info.EscrowAddress),
		chain.UUIDToBytes32(reservationID),
	)
	return signed, err
}

func signCompleteSegmentTxs(tcpClient *TCPClient, rideID, targetSegmentID uuid.UUID) ([]string, error) {
	if tcpClient.Wallet == nil {
		return nil, nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return nil, err
	}
	paxResp, ok := fetchRidePassengersSilent(tcpClient, rideID)
	if !ok {
		return nil, nil
	}

	type target struct {
		resID  uuid.UUID
		segIdx int
	}
	var targets []target
	seen := make(map[string]bool)
	for _, seg := range paxResp.Segments {
		if targetSegmentID != uuid.Nil && seg.SegmentID != targetSegmentID {
			continue
		}
		for _, p := range seg.Passengers {
			if p.ReservationID == uuid.Nil || p.NoShow {
				continue
			}
			key := fmt.Sprintf("%s:%d", p.ReservationID, p.SegmentIndex)
			if !seen[key] {
				seen[key] = true
				targets = append(targets, target{resID: p.ReservationID, segIdx: p.SegmentIndex})
			}
		}
	}

	signed := make([]string, 0, len(targets))
	nonce := info.Nonce
	for _, t := range targets {
		txHex, _, sErr := chain.SignCompleteSegment(
			tcpClient.Wallet, info.ChainID, nonce,
			common.HexToAddress(info.EscrowAddress),
			chain.UUIDToBytes32(t.resID), big.NewInt(int64(t.segIdx)),
		)
		if sErr != nil {
			return nil, sErr
		}
		signed = append(signed, txHex)
		nonce++
	}
	return signed, nil
}

func signCancelRideTxs(tcpClient *TCPClient, rideID uuid.UUID) ([]string, error) {
	if tcpClient.Wallet == nil {
		return nil, nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return nil, err
	}
	paxResp, ok := fetchRidePassengersSilent(tcpClient, rideID)
	if !ok {
		return nil, nil
	}

	type target struct {
		resID  uuid.UUID
		segIdx int
	}
	var targets []target
	seen := make(map[uuid.UUID]bool)
	for _, seg := range paxResp.Segments {
		for _, p := range seg.Passengers {
			if p.ReservationID == uuid.Nil || p.NoShow || seen[p.ReservationID] {
				continue
			}
			seen[p.ReservationID] = true
			targets = append(targets, target{resID: p.ReservationID, segIdx: p.SegmentIndex})
		}
	}

	signed := make([]string, 0, len(targets))
	nonce := info.Nonce
	for _, t := range targets {
		txHex, _, sErr := chain.SignCancelByDriver(
			tcpClient.Wallet, info.ChainID, nonce,
			common.HexToAddress(info.EscrowAddress),
			chain.UUIDToBytes32(t.resID), big.NewInt(int64(t.segIdx)),
		)
		if sErr != nil {
			return nil, sErr
		}
		signed = append(signed, txHex)
		nonce++
	}
	return signed, nil
}

func fetchRidePassengersSilent(tcpClient *TCPClient, rideID uuid.UUID) (*protocol.RidePassengersResponse, bool) {
	payload, _ := json.Marshal(protocol.GetRidePassengersRequest{RideID: rideID})
	resp, err := tcpClient.Send(protocol.Request{Action: protocol.ActionGetRidePassengers, Payload: payload})
	if err != nil || resp.Success != "success" {
		return nil, false
	}
	var data protocol.RidePassengersResponse
	if err := json.Unmarshal(resp.Payload, &data); err != nil {
		return nil, false
	}
	return &data, true
}

func signReportNoShowTx(tcpClient *TCPClient, reservationID uuid.UUID, segmentIndex int, reason string) (string, error) {
	if tcpClient.Wallet == nil || reservationID == uuid.Nil {
		return "", nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return "", err
	}
	signed, _, err := chain.SignReportNoShow(
		tcpClient.Wallet, info.ChainID, info.Nonce,
		common.HexToAddress(info.EscrowAddress),
		chain.UUIDToBytes32(reservationID), big.NewInt(int64(segmentIndex)), reason,
	)
	return signed, err
}

func signRateDriverTx(tcpClient *TCPClient, reservationID uuid.UUID, segmentIndex, score int, comment string) (string, error) {
	if tcpClient.Wallet == nil || reservationID == uuid.Nil {
		return "", nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return "", err
	}
	signed, _, err := chain.SignRateDriver(
		tcpClient.Wallet, info.ChainID, info.Nonce,
		common.HexToAddress(info.ReputationAddress),
		chain.UUIDToBytes32(reservationID), big.NewInt(int64(segmentIndex)), uint8(score), comment,
	)
	return signed, err
}

func signRatePassengerTx(tcpClient *TCPClient, reservationID uuid.UUID, segmentIndex, score int, comment string) (string, error) {
	if tcpClient.Wallet == nil || reservationID == uuid.Nil {
		return "", nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return "", err
	}
	signed, _, err := chain.SignRatePassenger(
		tcpClient.Wallet, info.ChainID, info.Nonce,
		common.HexToAddress(info.ReputationAddress),
		chain.UUIDToBytes32(reservationID), big.NewInt(int64(segmentIndex)), uint8(score), comment,
	)
	return signed, err
}

func signFileComplaintTx(tcpClient *TCPClient, reservationID uuid.UUID, segmentIndex int, targetWallet, comment string) (string, error) {
	if tcpClient.Wallet == nil || reservationID == uuid.Nil || !common.IsHexAddress(targetWallet) {
		return "", nil
	}
	info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex())
	if err != nil || !enabled {
		return "", err
	}
	signed, _, err := chain.SignFileComplaint(
		tcpClient.Wallet, info.ChainID, info.Nonce,
		common.HexToAddress(info.ReputationAddress),
		chain.UUIDToBytes32(reservationID), big.NewInt(int64(segmentIndex)),
		common.HexToAddress(targetWallet), comment,
	)
	return signed, err
}
