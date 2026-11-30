package protocol

type GetChainInfoRequest struct {
	WalletAddress string `json:"wallet_address,omitempty"`
}

type ChainInfoResponse struct {
	Enabled           bool   `json:"enabled"`
	ChainID           int64  `json:"chain_id,omitempty"`
	TokenAddress      string `json:"token_address,omitempty"`
	IdentityAddress   string `json:"identity_address,omitempty"`
	ReputationAddress string `json:"reputation_address,omitempty"`
	EscrowAddress     string `json:"escrow_address,omitempty"`
	WalletAddress     string `json:"wallet_address,omitempty"`
	Nonce             uint64 `json:"nonce"`
	BalanceCents      int64  `json:"balance_cents"`
}

type SubmitSignedTxRequest struct {
	SignedTx string `json:"signed_tx"`
}

type SubmitSignedTxResponse struct {
	TxHash string `json:"tx_hash"`
}
