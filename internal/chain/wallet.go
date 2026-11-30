package chain

import (
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type Wallet struct {
	Key     *ecdsa.PrivateKey
	Address common.Address
}

func NewRandomWallet() (*Wallet, error) {
	key, err := crypto.GenerateKey()
	if err != nil {
		return nil, err
	}
	return &Wallet{Key: key, Address: crypto.PubkeyToAddress(key.PublicKey)}, nil
}

func WalletFromHex(hexKey string) (*Wallet, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(hexKey), "0x")
	key, err := crypto.HexToECDSA(clean)
	if err != nil {
		return nil, fmt.Errorf("chave privada inválida: %w", err)
	}
	return &Wallet{Key: key, Address: crypto.PubkeyToAddress(key.PublicKey)}, nil
}

func DeterministicWallet(seed string) (*Wallet, error) {
	if seed == "" {
		return nil, errors.New("seed da carteira não pode ser vazia")
	}
	digest := crypto.Keccak256([]byte(seed))
	key, err := crypto.ToECDSA(digest)
	if err != nil {
		return nil, err
	}
	return &Wallet{Key: key, Address: crypto.PubkeyToAddress(key.PublicKey)}, nil
}

func LoadWalletFromFile(path string) (*Wallet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return WalletFromHex(string(data))
}

func LoadOrCreateWallet(dir, email string) (*Wallet, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	safeName := strings.NewReplacer("@", "_at_", "/", "_", "\\", "_", "..", "_").Replace(strings.ToLower(strings.TrimSpace(email)))
	if safeName == "" {
		return nil, errors.New("identificador da carteira inválido")
	}
	path := filepath.Join(dir, safeName+".key")
	if data, err := os.ReadFile(path); err == nil {
		return WalletFromHex(string(data))
	}

	w, err := NewRandomWallet()
	if err != nil {
		return nil, err
	}
	hexKey := "0x" + hex.EncodeToString(crypto.FromECDSA(w.Key))
	if err := os.WriteFile(path, []byte(hexKey), 0o600); err != nil {
		return nil, err
	}
	return w, nil
}
