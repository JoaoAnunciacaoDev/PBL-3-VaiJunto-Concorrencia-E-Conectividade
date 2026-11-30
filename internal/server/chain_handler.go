package server

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/protocol"
	"github.com/ethereum/go-ethereum/common"
)

const chainTxTimeout = 30 * time.Second

func (s *Server) handleGetChainInfo(payload json.RawMessage, session *Session) protocol.Response {
	var dto protocol.GetChainInfoRequest
	if len(payload) > 0 && string(payload) != "null" {
		if err := protocol.UnmarshalStrict(payload, &dto); err != nil {
			return protocol.Response{Success: "error", Message: "Requisição inválida: " + err.Error()}
		}
	}

	if s.chain == nil {
		return chainJSONResponse(protocol.ChainInfoResponse{Enabled: false}, "Blockchain desabilitada neste nó.")
	}

	walletHex := strings.TrimSpace(dto.WalletAddress)
	if walletHex == "" && session != nil && session.IsAuthenticated() {
		if user, err := s.repository.GetUserByID(session.UserID); err == nil {
			walletHex = user.WalletAddress
		}
	}

	resp := protocol.ChainInfoResponse{
		Enabled:           true,
		ChainID:           s.chain.Addresses.ChainID,
		TokenAddress:      s.chain.Addresses.Token,
		IdentityAddress:   s.chain.Addresses.Identity,
		ReputationAddress: s.chain.Addresses.Reputation,
		EscrowAddress:     s.chain.Addresses.Escrow,
		WalletAddress:     walletHex,
	}

	if common.IsHexAddress(walletHex) {
		addr := common.HexToAddress(walletHex)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if nonce, err := s.chain.PendingNonce(ctx, addr); err == nil {
			resp.Nonce = nonce
		}
		if bal, err := s.chain.BalanceOf(ctx, addr); err == nil {
			resp.BalanceCents = bal.Int64()
		}
	}

	return chainJSONResponse(resp, "Informações da blockchain obtidas.")
}

func (s *Server) handleSubmitSignedTx(payload json.RawMessage, _ *Session) protocol.Response {
	if s.chain == nil {
		return protocol.Response{Success: "error", Message: "Blockchain não está configurada neste servidor."}
	}

	var dto protocol.SubmitSignedTxRequest
	if err := protocol.UnmarshalStrict(payload, &dto); err != nil || strings.TrimSpace(dto.SignedTx) == "" {
		return protocol.Response{Success: "error", Message: "Transação assinada é obrigatória."}
	}

	txHash, err := s.sendChainTx(dto.SignedTx)
	if err != nil {
		return protocol.Response{Success: "error", Message: err.Error()}
	}

	return chainJSONResponse(protocol.SubmitSignedTxResponse{TxHash: txHash}, "Transação confirmada na blockchain.")
}

func (s *Server) sendChainTx(signedTx string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), chainTxTimeout)
	defer cancel()

	receipt, err := s.chain.SendRawTxAndWait(ctx, signedTx)
	if err != nil {
		return "", err
	}
	return receipt.TxHash.Hex(), nil
}

func chainJSONResponse(data any, message string) protocol.Response {
	payload, err := json.Marshal(data)
	if err != nil {
		return protocol.Response{Success: "error", Message: "Erro ao serializar resposta."}
	}
	return protocol.Response{Success: "success", Message: message, Payload: payload}
}
