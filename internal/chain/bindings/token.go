// Code generated - DO NOT EDIT.

package bindings

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

var VaiJuntoTokenMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"allowance\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"decimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"mint\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"minters\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setMinter\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"allowed\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transfer\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Minted\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MinterUpdated\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"allowed\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
	Bin: "0x608060405234801561001057600080fd5b50600080546001600160a01b03191633908117825580825260046020908152604092839020805460ff19166001908117909155925192835290917fb21afb9ce9be0a676f8f317ff0ca072fb89a4f8ce2d1b6fe80f8755c14f1cb19910160405180910390a26109a5806100846000396000f3fe608060405234801561001057600080fd5b50600436106100cf5760003560e01c806370a082311161008c578063a9059cbb11610066578063a9059cbb146101fe578063cf456ae714610211578063dd62ed3e14610226578063f46eccc41461025157600080fd5b806370a08231146101915780638da5cb5b146101b157806395d89b41146101dc57600080fd5b806306fdde03146100d4578063095ea7b31461011757806318160ddd1461013a57806323b872dd14610151578063313ce5671461016457806340c10f191461017e575b600080fd5b6101016040518060400160405280600e81526020016d2b30b4a53ab73a37902a37b5b2b760911b81525081565b60405161010e91906107d2565b60405180910390f35b61012a61012536600461083c565b610274565b604051901515815260200161010e565b61014360015481565b60405190815260200161010e565b61012a61015f366004610866565b610328565b61016c600281565b60405160ff909116815260200161010e565b61012a61018c36600461083c565b61042c565b61014361019f3660046108a2565b60026020526000908152604090205481565b6000546101c4906001600160a01b031681565b6040516001600160a01b03909116815260200161010e565b6101016040518060400160405280600381526020016215929560ea1b81525081565b61012a61020c36600461083c565b610594565b61022461021f3660046108c4565b6105aa565b005b610143610234366004610900565b600360209081526000928352604080842090915290825290205481565b61012a61025f3660046108a2565b60046020526000908152604090205460ff1681565b60006001600160a01b0383166102c35760405162461bcd60e51b815260206004820152600f60248201526e24b73b30b634b21039b832b73232b960891b60448201526064015b60405180910390fd5b3360008181526003602090815260408083206001600160a01b03881680855290835292819020869055518581529192917f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925910160405180910390a35060015b92915050565b6000336001600160a01b03851614610417576001600160a01b0384166000908152600360209081526040808320338452909152902054828110156103a75760405162461bcd60e51b8152602060048201526016602482015275496e73756666696369656e7420616c6c6f77616e636560501b60448201526064016102ba565b6000198114610415576103ba8382610949565b6001600160a01b038616600081815260036020908152604080832033808552908352928190208590555193845290927f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925910160405180910390a35b505b610422848484610697565b5060019392505050565b3360009081526004602052604081205460ff166104795760405162461bcd60e51b815260206004820152600b60248201526a27b7363c9036b4b73a32b960a91b60448201526064016102ba565b6001600160a01b0383166104c35760405162461bcd60e51b8152602060048201526011602482015270125b9d985b1a59081c9958da5c1a595b9d607a1b60448201526064016102ba565b81600160008282546104d5919061095c565b90915550506001600160a01b0383166000908152600260205260408120805484929061050290849061095c565b90915550506040518281526001600160a01b038416906000907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9060200160405180910390a3826001600160a01b03167f30385c845b448a36257a6a1716e6ad2e1bc2cbe333cde1e69fe849ad6511adfe8360405161058391815260200190565b60405180910390a250600192915050565b60006105a1338484610697565b50600192915050565b6000546001600160a01b031633146105f15760405162461bcd60e51b815260206004820152600a60248201526927b7363c9037bbb732b960b11b60448201526064016102ba565b6001600160a01b0382166106385760405162461bcd60e51b815260206004820152600e60248201526d24b73b30b634b21036b4b73a32b960911b60448201526064016102ba565b6001600160a01b038216600081815260046020908152604091829020805460ff191685151590811790915591519182527fb21afb9ce9be0a676f8f317ff0ca072fb89a4f8ce2d1b6fe80f8755c14f1cb19910160405180910390a25050565b6001600160a01b0382166106e15760405162461bcd60e51b8152602060048201526011602482015270125b9d985b1a59081c9958da5c1a595b9d607a1b60448201526064016102ba565b6001600160a01b038316600090815260026020526040902054818110156107415760405162461bcd60e51b8152602060048201526014602482015273496e73756666696369656e742062616c616e636560601b60448201526064016102ba565b6001600160a01b0380851660009081526002602052604080822085850390559185168152908120805484929061077890849061095c565b92505081905550826001600160a01b0316846001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef846040516107c491815260200190565b60405180910390a350505050565b600060208083528351808285015260005b818110156107ff578581018301518582016040015282016107e3565b506000604082860101526040601f19601f8301168501019250505092915050565b80356001600160a01b038116811461083757600080fd5b919050565b6000806040838503121561084f57600080fd5b61085883610820565b946020939093013593505050565b60008060006060848603121561087b57600080fd5b61088484610820565b925061089260208501610820565b9150604084013590509250925092565b6000602082840312156108b457600080fd5b6108bd82610820565b9392505050565b600080604083850312156108d757600080fd5b6108e083610820565b9150602083013580151581146108f557600080fd5b809150509250929050565b6000806040838503121561091357600080fd5b61091c83610820565b915061092a60208401610820565b90509250929050565b634e487b7160e01b600052601160045260246000fd5b8181038181111561032257610322610933565b808201808211156103225761032261093356fea2646970667358221220fcd69e1aa064ff7107e140a0e47361f8f9b1ac59c6d7f2ed8203a409ef9e515b64736f6c63430008140033",
}

var VaiJuntoTokenABI = VaiJuntoTokenMetaData.ABI

var VaiJuntoTokenBin = VaiJuntoTokenMetaData.Bin

func DeployVaiJuntoToken(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *VaiJuntoToken, error) {
	parsed, err := VaiJuntoTokenMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VaiJuntoTokenBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VaiJuntoToken{VaiJuntoTokenCaller: VaiJuntoTokenCaller{contract: contract}, VaiJuntoTokenTransactor: VaiJuntoTokenTransactor{contract: contract}, VaiJuntoTokenFilterer: VaiJuntoTokenFilterer{contract: contract}}, nil
}

type VaiJuntoToken struct {
	VaiJuntoTokenCaller
	VaiJuntoTokenTransactor
	VaiJuntoTokenFilterer
}

type VaiJuntoTokenCaller struct {
	contract *bind.BoundContract
}

type VaiJuntoTokenTransactor struct {
	contract *bind.BoundContract
}

type VaiJuntoTokenFilterer struct {
	contract *bind.BoundContract
}

type VaiJuntoTokenSession struct {
	Contract     *VaiJuntoToken
	CallOpts     bind.CallOpts
	TransactOpts bind.TransactOpts
}

type VaiJuntoTokenCallerSession struct {
	Contract *VaiJuntoTokenCaller
	CallOpts bind.CallOpts
}

type VaiJuntoTokenTransactorSession struct {
	Contract     *VaiJuntoTokenTransactor
	TransactOpts bind.TransactOpts
}

type VaiJuntoTokenRaw struct {
	Contract *VaiJuntoToken
}

type VaiJuntoTokenCallerRaw struct {
	Contract *VaiJuntoTokenCaller
}

type VaiJuntoTokenTransactorRaw struct {
	Contract *VaiJuntoTokenTransactor
}

func NewVaiJuntoToken(address common.Address, backend bind.ContractBackend) (*VaiJuntoToken, error) {
	contract, err := bindVaiJuntoToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoToken{VaiJuntoTokenCaller: VaiJuntoTokenCaller{contract: contract}, VaiJuntoTokenTransactor: VaiJuntoTokenTransactor{contract: contract}, VaiJuntoTokenFilterer: VaiJuntoTokenFilterer{contract: contract}}, nil
}

func NewVaiJuntoTokenCaller(address common.Address, caller bind.ContractCaller) (*VaiJuntoTokenCaller, error) {
	contract, err := bindVaiJuntoToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenCaller{contract: contract}, nil
}

func NewVaiJuntoTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*VaiJuntoTokenTransactor, error) {
	contract, err := bindVaiJuntoToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenTransactor{contract: contract}, nil
}

func NewVaiJuntoTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*VaiJuntoTokenFilterer, error) {
	contract, err := bindVaiJuntoToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenFilterer{contract: contract}, nil
}

func bindVaiJuntoToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VaiJuntoTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

func (_VaiJuntoToken *VaiJuntoTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoToken.Contract.VaiJuntoTokenCaller.contract.Call(opts, result, method, params...)
}

func (_VaiJuntoToken *VaiJuntoTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.VaiJuntoTokenTransactor.contract.Transfer(opts)
}

func (_VaiJuntoToken *VaiJuntoTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.VaiJuntoTokenTransactor.contract.Transact(opts, method, params...)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoToken.Contract.contract.Call(opts, result, method, params...)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.contract.Transfer(opts)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.contract.Transact(opts, method, params...)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.Allowance(&_VaiJuntoToken.CallOpts, arg0, arg1)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.Allowance(&_VaiJuntoToken.CallOpts, arg0, arg1)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.BalanceOf(&_VaiJuntoToken.CallOpts, arg0)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.BalanceOf(&_VaiJuntoToken.CallOpts, arg0)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) Decimals() (uint8, error) {
	return _VaiJuntoToken.Contract.Decimals(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Decimals() (uint8, error) {
	return _VaiJuntoToken.Contract.Decimals(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) Minters(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "minters", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) Minters(arg0 common.Address) (bool, error) {
	return _VaiJuntoToken.Contract.Minters(&_VaiJuntoToken.CallOpts, arg0)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Minters(arg0 common.Address) (bool, error) {
	return _VaiJuntoToken.Contract.Minters(&_VaiJuntoToken.CallOpts, arg0)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) Name() (string, error) {
	return _VaiJuntoToken.Contract.Name(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Name() (string, error) {
	return _VaiJuntoToken.Contract.Name(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) Owner() (common.Address, error) {
	return _VaiJuntoToken.Contract.Owner(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Owner() (common.Address, error) {
	return _VaiJuntoToken.Contract.Owner(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) Symbol() (string, error) {
	return _VaiJuntoToken.Contract.Symbol(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Symbol() (string, error) {
	return _VaiJuntoToken.Contract.Symbol(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

func (_VaiJuntoToken *VaiJuntoTokenSession) TotalSupply() (*big.Int, error) {
	return _VaiJuntoToken.Contract.TotalSupply(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _VaiJuntoToken.Contract.TotalSupply(&_VaiJuntoToken.CallOpts)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "approve", spender, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Approve(&_VaiJuntoToken.TransactOpts, spender, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Approve(&_VaiJuntoToken.TransactOpts, spender, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactor) Mint(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "mint", to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenSession) Mint(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Mint(&_VaiJuntoToken.TransactOpts, to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) Mint(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Mint(&_VaiJuntoToken.TransactOpts, to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactor) SetMinter(opts *bind.TransactOpts, account common.Address, allowed bool) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "setMinter", account, allowed)
}

func (_VaiJuntoToken *VaiJuntoTokenSession) SetMinter(account common.Address, allowed bool) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.SetMinter(&_VaiJuntoToken.TransactOpts, account, allowed)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) SetMinter(account common.Address, allowed bool) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.SetMinter(&_VaiJuntoToken.TransactOpts, account, allowed)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "transfer", to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Transfer(&_VaiJuntoToken.TransactOpts, to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Transfer(&_VaiJuntoToken.TransactOpts, to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "transferFrom", from, to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.TransferFrom(&_VaiJuntoToken.TransactOpts, from, to, amount)
}

func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.TransferFrom(&_VaiJuntoToken.TransactOpts, from, to, amount)
}

type VaiJuntoTokenApprovalIterator struct {
	Event *VaiJuntoTokenApproval

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoTokenApprovalIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}

	select {
	case log := <-it.logs:
		it.Event = new(VaiJuntoTokenApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

func (it *VaiJuntoTokenApprovalIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*VaiJuntoTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenApprovalIterator{contract: _VaiJuntoToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoTokenApproval)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseApproval(log types.Log) (*VaiJuntoTokenApproval, error) {
	event := new(VaiJuntoTokenApproval)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoTokenMintedIterator struct {
	Event *VaiJuntoTokenMinted

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoTokenMintedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenMinted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}

	select {
	case log := <-it.logs:
		it.Event = new(VaiJuntoTokenMinted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

func (it *VaiJuntoTokenMintedIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoTokenMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoTokenMinted struct {
	To     common.Address
	Amount *big.Int
	Raw    types.Log
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterMinted(opts *bind.FilterOpts, to []common.Address) (*VaiJuntoTokenMintedIterator, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "Minted", toRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenMintedIterator{contract: _VaiJuntoToken.contract, event: "Minted", logs: logs, sub: sub}, nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchMinted(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenMinted, to []common.Address) (event.Subscription, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "Minted", toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoTokenMinted)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "Minted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseMinted(log types.Log) (*VaiJuntoTokenMinted, error) {
	event := new(VaiJuntoTokenMinted)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "Minted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoTokenMinterUpdatedIterator struct {
	Event *VaiJuntoTokenMinterUpdated

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoTokenMinterUpdatedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenMinterUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}

	select {
	case log := <-it.logs:
		it.Event = new(VaiJuntoTokenMinterUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

func (it *VaiJuntoTokenMinterUpdatedIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoTokenMinterUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoTokenMinterUpdated struct {
	Account common.Address
	Allowed bool
	Raw     types.Log
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterMinterUpdated(opts *bind.FilterOpts, account []common.Address) (*VaiJuntoTokenMinterUpdatedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "MinterUpdated", accountRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenMinterUpdatedIterator{contract: _VaiJuntoToken.contract, event: "MinterUpdated", logs: logs, sub: sub}, nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchMinterUpdated(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenMinterUpdated, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "MinterUpdated", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoTokenMinterUpdated)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "MinterUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseMinterUpdated(log types.Log) (*VaiJuntoTokenMinterUpdated, error) {
	event := new(VaiJuntoTokenMinterUpdated)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "MinterUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoTokenTransferIterator struct {
	Event *VaiJuntoTokenTransfer

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoTokenTransferIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}

	select {
	case log := <-it.logs:
		it.Event = new(VaiJuntoTokenTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

func (it *VaiJuntoTokenTransferIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*VaiJuntoTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenTransferIterator{contract: _VaiJuntoToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoTokenTransfer)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseTransfer(log types.Log) (*VaiJuntoTokenTransfer, error) {
	event := new(VaiJuntoTokenTransfer)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
