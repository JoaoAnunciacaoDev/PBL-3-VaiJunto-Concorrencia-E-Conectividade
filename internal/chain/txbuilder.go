package chain

import (
	"fmt"
	"math/big"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

const (
	defaultCallGasLimit  uint64 = 500_000
	escrowActionGasLimit uint64 = 1_500_000
)

func signContractCall(w *Wallet, chainID int64, nonce uint64, to common.Address, data []byte, gasLimit uint64) (string, common.Hash, error) {
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &to,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: big.NewInt(0),
		Data:     data,
	})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(chainID)), w.Key)
	if err != nil {
		return "", common.Hash{}, err
	}
	bin, err := signed.MarshalBinary()
	if err != nil {
		return "", common.Hash{}, err
	}
	return common.Bytes2Hex(bin), signed.Hash(), nil
}

func packMethod(meta *bind.MetaData, method string, args ...any) ([]byte, error) {
	parsed, err := meta.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("carregar ABI: %w", err)
	}
	return packParsed(parsed, method, args...)
}

func packParsed(parsed *abi.ABI, method string, args ...any) ([]byte, error) {
	return parsed.Pack(method, args...)
}

func SignApproveToken(w *Wallet, chainID int64, nonce uint64, tokenAddr, spender common.Address, amount *big.Int) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoTokenMetaData, "approve", spender, amount)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, tokenAddr, data, defaultCallGasLimit)
}

func SignRegisterIdentity(w *Wallet, chainID int64, nonce uint64, identityAddr common.Address, idHash [32]byte, companyID string, role uint8) (string, common.Hash, error) {
	data, err := packMethod(bindings.IdentityRegistryMetaData, "register", idHash, companyID, role)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, identityAddr, data, defaultCallGasLimit)
}

func SignUpdateCompany(w *Wallet, chainID int64, nonce uint64, identityAddr common.Address, newCompanyID string) (string, common.Hash, error) {
	data, err := packMethod(bindings.IdentityRegistryMetaData, "updateCompany", newCompanyID)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, identityAddr, data, defaultCallGasLimit)
}

func SignCreateItinerary(w *Wallet, chainID int64, nonce uint64, escrowAddr common.Address, itineraryID [32]byte, segments []bindings.VaiJuntoEscrowSegmentInput) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoEscrowMetaData, "createItinerary", itineraryID, segments)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, escrowAddr, data, escrowActionGasLimit)
}

func SignCompleteSegment(w *Wallet, chainID int64, nonce uint64, escrowAddr common.Address, itineraryID [32]byte, segmentIndex *big.Int) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoEscrowMetaData, "completeSegment", itineraryID, segmentIndex)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, escrowAddr, data, escrowActionGasLimit)
}

func SignCancelByPassenger(w *Wallet, chainID int64, nonce uint64, escrowAddr common.Address, itineraryID [32]byte) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoEscrowMetaData, "cancelByPassenger", itineraryID)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, escrowAddr, data, escrowActionGasLimit)
}

func SignCancelByDriver(w *Wallet, chainID int64, nonce uint64, escrowAddr common.Address, itineraryID [32]byte, segmentIndex *big.Int) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoEscrowMetaData, "cancelByDriver", itineraryID, segmentIndex)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, escrowAddr, data, escrowActionGasLimit)
}

func SignReportNoShow(w *Wallet, chainID int64, nonce uint64, escrowAddr common.Address, itineraryID [32]byte, segmentIndex *big.Int, reason string) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoEscrowMetaData, "reportNoShow", itineraryID, segmentIndex, reason)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, escrowAddr, data, escrowActionGasLimit)
}

func SignRateDriver(w *Wallet, chainID int64, nonce uint64, repAddr common.Address, itineraryID [32]byte, segmentIndex *big.Int, score uint8, comment string) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoReputationMetaData, "rateDriver", itineraryID, segmentIndex, score, comment)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, repAddr, data, defaultCallGasLimit)
}

func SignRatePassenger(w *Wallet, chainID int64, nonce uint64, repAddr common.Address, itineraryID [32]byte, segmentIndex *big.Int, score uint8, comment string) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoReputationMetaData, "ratePassenger", itineraryID, segmentIndex, score, comment)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, repAddr, data, defaultCallGasLimit)
}

func SignFileComplaint(w *Wallet, chainID int64, nonce uint64, repAddr common.Address, itineraryID [32]byte, segmentIndex *big.Int, target common.Address, comment string) (string, common.Hash, error) {
	data, err := packMethod(bindings.VaiJuntoReputationMetaData, "fileComplaint", itineraryID, segmentIndex, target, comment)
	if err != nil {
		return "", common.Hash{}, err
	}
	return signContractCall(w, chainID, nonce, repAddr, data, defaultCallGasLimit)
}
