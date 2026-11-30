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

type Client struct {
	eth        *ethclient.Client
	Addresses  Addresses
	ChainID    *big.Int
	Token      *bindings.VaiJuntoToken
	Identity   *bindings.IdentityRegistry
	Reputation *bindings.VaiJuntoReputation
	Escrow     *bindings.VaiJuntoEscrow
}

func Dial(ctx context.Context, rpcURL string, addrs Addresses) (*Client, error) {
	eth, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf("conectar ao nó RPC %s: %w", rpcURL, err)
	}

	chainID := big.NewInt(addrs.ChainID)
	if chainID.Sign() <= 0 {
		netID, err := eth.ChainID(ctx)
		if err != nil {
			eth.Close()
			return nil, fmt.Errorf("consultar chainID: %w", err)
		}
		chainID = netID
	}

	token, err := bindings.NewVaiJuntoToken(addrs.TokenAddr(), eth)
	if err != nil {
		eth.Close()
		return nil, err
	}
	identity, err := bindings.NewIdentityRegistry(addrs.IdentityAddr(), eth)
	if err != nil {
		eth.Close()
		return nil, err
	}
	reputation, err := bindings.NewVaiJuntoReputation(addrs.ReputationAddr(), eth)
	if err != nil {
		eth.Close()
		return nil, err
	}
	escrow, err := bindings.NewVaiJuntoEscrow(addrs.EscrowAddr(), eth)
	if err != nil {
		eth.Close()
		return nil, err
	}

	return &Client{
		eth:        eth,
		Addresses:  addrs,
		ChainID:    chainID,
		Token:      token,
		Identity:   identity,
		Reputation: reputation,
		Escrow:     escrow,
	}, nil
}

func (c *Client) Close() {
	if c.eth != nil {
		c.eth.Close()
	}
}

func (c *Client) PendingNonce(ctx context.Context, addr common.Address) (uint64, error) {
	return c.eth.PendingNonceAt(ctx, addr)
}

func (c *Client) BalanceOf(ctx context.Context, addr common.Address) (*big.Int, error) {
	return c.Token.BalanceOf(&bind.CallOpts{Context: ctx}, addr)
}

func (c *Client) SendRawTxAndWait(ctx context.Context, signedTxHex string) (*types.Receipt, error) {
	raw := common.FromHex(signedTxHex)
	var tx types.Transaction
	if err := tx.UnmarshalBinary(raw); err != nil {
		return nil, fmt.Errorf("decodificar transação assinada: %w", err)
	}
	if err := c.eth.SendTransaction(ctx, &tx); err != nil {
		return nil, fmt.Errorf("enviar transação à rede: %w", err)
	}
	receipt, err := bind.WaitMined(ctx, c.eth, &tx)
	if err != nil {
		return nil, fmt.Errorf("aguardar mineração (%s): %w", tx.Hash().Hex(), err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return receipt, fmt.Errorf("transação revertida pela EVM (tx=%s)", tx.Hash().Hex())
	}
	return receipt, nil
}

func (c *Client) MintTokens(ctx context.Context, minter *Wallet, to common.Address, amountCents *big.Int) (*types.Receipt, error) {
	auth, err := newZeroGasAuth(minter, c.ChainID, 200_000)
	if err != nil {
		return nil, err
	}
	auth.Context = ctx
	tx, err := c.Token.Mint(auth, to, amountCents)
	if err != nil {
		return nil, err
	}
	receipt, err := bind.WaitMined(ctx, c.eth, tx)
	if err != nil {
		return nil, err
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return receipt, fmt.Errorf("mint revertido (tx=%s)", tx.Hash().Hex())
	}
	return receipt, nil
}

func (c *Client) GetItinerary(ctx context.Context, itineraryID [32]byte) (bindings.VaiJuntoEscrowItinerary, error) {
	return c.Escrow.GetItinerary(&bind.CallOpts{Context: ctx}, itineraryID)
}

func (c *Client) GetSegments(ctx context.Context, itineraryID [32]byte) ([]bindings.VaiJuntoEscrowSegmentState, error) {
	return c.Escrow.GetSegments(&bind.CallOpts{Context: ctx}, itineraryID)
}

func (c *Client) GetReputationSummary(ctx context.Context, user common.Address) (bindings.VaiJuntoReputationReputationSummary, error) {
	return c.Reputation.GetSummary(&bind.CallOpts{Context: ctx}, user)
}

func (c *Client) GetReputationRecords(ctx context.Context, user common.Address) ([]bindings.VaiJuntoReputationReputationRecord, error) {
	return c.Reputation.GetRecords(&bind.CallOpts{Context: ctx}, user)
}

func (c *Client) GetIdentity(ctx context.Context, wallet common.Address) (bindings.IdentityRegistryIdentity, error) {
	return c.Identity.GetIdentity(&bind.CallOpts{Context: ctx}, wallet)
}

func (c *Client) ResolveWallet(ctx context.Context, idHash [32]byte) (common.Address, error) {
	return c.Identity.ResolveWallet(&bind.CallOpts{Context: ctx}, idHash)
}
