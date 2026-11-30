package chain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/chain/bindings"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func newZeroGasAuth(w *Wallet, chainID *big.Int, gasLimit uint64) (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(w.Key, chainID)
	if err != nil {
		return nil, err
	}
	auth.GasPrice = big.NewInt(0)
	auth.GasLimit = gasLimit
	return auth, nil
}

func waitDeploy(ctx context.Context, eth *ethclient.Client, name string, addr common.Address, tx *types.Transaction, err error) (common.Address, error) {
	if err != nil {
		return common.Address{}, fmt.Errorf("deploy %s: %w", name, err)
	}
	receipt, err := bind.WaitMined(ctx, eth, tx)
	if err != nil {
		return common.Address{}, fmt.Errorf("mineração %s: %w", name, err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return common.Address{}, fmt.Errorf("deploy %s revertido (tx=%s)", name, tx.Hash().Hex())
	}
	return addr, nil
}

func DeployAll(ctx context.Context, rpcURL string, deployer *Wallet, chainID int64) (Addresses, error) {
	eth, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return Addresses{}, fmt.Errorf("conectar RPC %s: %w", rpcURL, err)
	}
	defer eth.Close()

	cid := big.NewInt(chainID)
	if cid.Sign() <= 0 {
		cid, err = eth.ChainID(ctx)
		if err != nil {
			return Addresses{}, fmt.Errorf("obter chainID: %w", err)
		}
	}

	makeAuth := func() (*bind.TransactOpts, error) {
		auth, aErr := newZeroGasAuth(deployer, cid, 4_000_000)
		if aErr != nil {
			return nil, aErr
		}
		auth.Context = ctx
		return auth, nil
	}

	auth, err := makeAuth()
	if err != nil {
		return Addresses{}, err
	}
	tAddr, tTx, _, tErr := bindings.DeployVaiJuntoToken(auth, eth)
	if _, err = waitDeploy(ctx, eth, "VaiJuntoToken", tAddr, tTx, tErr); err != nil {
		return Addresses{}, err
	}

	auth, err = makeAuth()
	if err != nil {
		return Addresses{}, err
	}
	iAddr, iTx, _, iErr := bindings.DeployIdentityRegistry(auth, eth)
	if _, err = waitDeploy(ctx, eth, "IdentityRegistry", iAddr, iTx, iErr); err != nil {
		return Addresses{}, err
	}

	auth, err = makeAuth()
	if err != nil {
		return Addresses{}, err
	}
	rAddr, rTx, repContract, rErr := bindings.DeployVaiJuntoReputation(auth, eth)
	if _, err = waitDeploy(ctx, eth, "VaiJuntoReputation", rAddr, rTx, rErr); err != nil {
		return Addresses{}, err
	}

	auth, err = makeAuth()
	if err != nil {
		return Addresses{}, err
	}
	eAddr, eTx, _, eErr := bindings.DeployVaiJuntoEscrow(auth, eth, tAddr, rAddr)
	if _, err = waitDeploy(ctx, eth, "VaiJuntoEscrow", eAddr, eTx, eErr); err != nil {
		return Addresses{}, err
	}

	auth, err = makeAuth()
	if err != nil {
		return Addresses{}, err
	}
	auth.GasLimit = 300_000
	linkTx, err := repContract.SetEscrow(auth, eAddr)
	if _, err = waitDeploy(ctx, eth, "SetEscrow", eAddr, linkTx, err); err != nil {
		return Addresses{}, err
	}

	return Addresses{
		ChainID:    cid.Int64(),
		Token:      tAddr.Hex(),
		Identity:   iAddr.Hex(),
		Reputation: rAddr.Hex(),
		Escrow:     eAddr.Hex(),
	}, nil
}
