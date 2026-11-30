package chain

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/google/uuid"
)

const DefaultChainID int64 = 13370

type Addresses struct {
	ChainID    int64  `json:"chain_id"`
	Token      string `json:"token"`
	Identity   string `json:"identity"`
	Reputation string `json:"reputation"`
	Escrow     string `json:"escrow"`
}

func (a Addresses) TokenAddr() common.Address      { return common.HexToAddress(a.Token) }
func (a Addresses) IdentityAddr() common.Address   { return common.HexToAddress(a.Identity) }
func (a Addresses) ReputationAddr() common.Address { return common.HexToAddress(a.Reputation) }
func (a Addresses) EscrowAddr() common.Address     { return common.HexToAddress(a.Escrow) }

func (a Addresses) IsValid() bool {
	return a.ChainID > 0 &&
		common.IsHexAddress(a.Token) &&
		common.IsHexAddress(a.Identity) &&
		common.IsHexAddress(a.Reputation) &&
		common.IsHexAddress(a.Escrow)
}

func SaveAddresses(path string, addrs Addresses) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("criar diretório de contratos: %w", err)
	}
	data, err := json.MarshalIndent(addrs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func LoadAddresses(path string) (Addresses, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Addresses{}, err
	}
	var addrs Addresses
	if err := json.Unmarshal(data, &addrs); err != nil {
		return Addresses{}, err
	}
	if !addrs.IsValid() {
		return Addresses{}, fmt.Errorf("endereços de contratos inválidos em %s", path)
	}
	return addrs, nil
}

// UUIDToBytes32 converte um UUID de 16 bytes para bytes32 (preenchido com zeros à direita).
func UUIDToBytes32(id uuid.UUID) [32]byte {
	var out [32]byte
	copy(out[:16], id[:])
	return out
}

// IdentityHash gera o keccak256 determinístico usado no IdentityRegistry.
func IdentityHash(raw string) [32]byte {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	return crypto.Keccak256Hash([]byte(normalized))
}
