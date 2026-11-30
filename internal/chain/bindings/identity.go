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

type IdentityRegistryIdentity struct {
	IdentityHash [32]byte
	Wallet       common.Address
	CompanyId    string
	Role         uint8
	RegisteredAt *big.Int
	Active       bool
}

var IdentityRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"ROLE_DRIVER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ROLE_PASSENGER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getIdentity\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structIdentityRegistry.Identity\",\"components\":[{\"name\":\"identityHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"companyId\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"role\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"registeredAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"active\",\"type\":\"bool\",\"internalType\":\"bool\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isRegistered\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"register\",\"inputs\":[{\"name\":\"identityHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"companyId\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"role\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"resolveWallet\",\"inputs\":[{\"name\":\"identityHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"updateCompany\",\"inputs\":[{\"name\":\"newCompanyId\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"CompanyUpdated\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newCompanyId\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityRegistered\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"identityHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"companyId\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"role\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
	Bin: "0x608060405234801561001057600080fd5b50610b4a806100206000396000f3fe608060405234801561001057600080fd5b506004361061007d5760003560e01c80639fcfea6a1161005b5780639fcfea6a146100fd578063a1cd994014610110578063c3c5a5471461012a578063ee0042ad1461016957600080fd5b806311ce13db146100825780632fea7b81146100c8578063385bce40146100e8575b600080fd5b6100ab61009036600461069c565b6000908152600160205260409020546001600160a01b031690565b6040516001600160a01b0390911681526020015b60405180910390f35b6100db6100d63660046106b5565b610171565b6040516100bf91906106e5565b6100fb6100f63660046107d6565b610298565b005b6100fb61010b36600461083b565b61059b565b610118600181565b60405160ff90911681526020016100bf565b6101596101383660046106b5565b6001600160a01b031660009081526020819052604090206005015460ff1690565b60405190151581526020016100bf565b610118600281565b6040805160c0808201835260008083526020808401829052606084860181905284018290526080840182905260a084018290526001600160a01b0386811683528282529185902085519384018652805484526001810154909216908301526002810180549394929391928401916101e79061087d565b80601f01602080910402602001604051908101604052809291908181526020018280546102139061087d565b80156102605780601f1061023557610100808354040283529160200191610260565b820191906000526020600020905b81548152906001019060200180831161024357829003601f168201915b5050509183525050600382015460ff908116602083015260048301546040830152600590920154909116151560609091015292915050565b836102e15760405162461bcd60e51b8152602060048201526014602482015273092dcecc2d8d2c840d2c8cadce8d2e8f290c2e6d60631b60448201526064015b60405180910390fd5b816103215760405162461bcd60e51b815260206004820152601060248201526f10dbdb5c185b9e481c995c5d5a5c995960821b60448201526064016102d8565b60ff811660011480610336575060ff81166002145b6103715760405162461bcd60e51b815260206004820152600c60248201526b496e76616c696420726f6c6560a01b60448201526064016102d8565b3360009081526020819052604090206005015460ff16156103d45760405162461bcd60e51b815260206004820152601960248201527f57616c6c657420616c726561647920726567697374657265640000000000000060448201526064016102d8565b6000848152600160205260409020546001600160a01b0316156104395760405162461bcd60e51b815260206004820152601b60248201527f4964656e7469747920616c72656164792072656769737465726564000000000060448201526064016102d8565b6040518060c00160405280858152602001336001600160a01b0316815260200184848080601f016020809104026020016040519081016040528093929190818152602001838380828437600092018290525093855250505060ff8416602080840191909152426040808501919091526001606090940184905233835282825291829020845181559084015192810180546001600160a01b0319166001600160a01b039094169390931790925582015160028201906104f7908261091c565b50606082015160038201805460ff90921660ff199283161790556080830151600483015560a09092015160059091018054911515919092161790556000848152600160205260409081902080546001600160a01b0319163390811790915590518591907f9c0d8db907f2c82b3e02ec4d4798a3420c8f89e5b7f107edcbb02b13fa3cbd639061058d908790879087904290610a05565b60405180910390a350505050565b3360009081526020819052604090206005015460ff166105f55760405162461bcd60e51b815260206004820152601560248201527415d85b1b195d081b9bdd081c9959da5cdd195c9959605a1b60448201526064016102d8565b806106355760405162461bcd60e51b815260206004820152601060248201526f10dbdb5c185b9e481c995c5d5a5c995960821b60448201526064016102d8565b336000908152602081905260409020600201610652828483610a2f565b50336001600160a01b03167fa63c165779fcf6dd77d1024f566b90dfe7d1eebe49c2b429a6febb96b36e82b983834260405161069093929190610af0565b60405180910390a25050565b6000602082840312156106ae57600080fd5b5035919050565b6000602082840312156106c757600080fd5b81356001600160a01b03811681146106de57600080fd5b9392505050565b6000602080835283518184015260018060a01b0381850151166040840152604084015160c0606085015280518060e086015260005b81811015610737578281018401518682016101000152830161071a565b50610100925060008382870101526060860151915061075b608086018360ff169052565b608086015160a086015260a0860151915061077a60c086018315159052565b601f01601f191693909301019392505050565b60008083601f84011261079f57600080fd5b50813567ffffffffffffffff8111156107b757600080fd5b6020830191508360208285010111156107cf57600080fd5b9250929050565b600080600080606085870312156107ec57600080fd5b84359350602085013567ffffffffffffffff81111561080a57600080fd5b6108168782880161078d565b909450925050604085013560ff8116811461083057600080fd5b939692955090935050565b6000806020838503121561084e57600080fd5b823567ffffffffffffffff81111561086557600080fd5b6108718582860161078d565b90969095509350505050565b600181811c9082168061089157607f821691505b6020821081036108b157634e487b7160e01b600052602260045260246000fd5b50919050565b634e487b7160e01b600052604160045260246000fd5b601f82111561091757600081815260208120601f850160051c810160208610156108f45750805b601f850160051c820191505b8181101561091357828155600101610900565b5050505b505050565b815167ffffffffffffffff811115610936576109366108b7565b61094a81610944845461087d565b846108cd565b602080601f83116001811461097f57600084156109675750858301515b600019600386901b1c1916600185901b178555610913565b600085815260208120601f198616915b828110156109ae5788860151825594840194600190910190840161098f565b50858210156109cc5787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b81835281816020850137506000828201602090810191909152601f909101601f19169091010190565b606081526000610a196060830186886109dc565b60ff949094166020830152506040015292915050565b67ffffffffffffffff831115610a4757610a476108b7565b610a5b83610a55835461087d565b836108cd565b6000601f841160018114610a8f5760008515610a775750838201355b600019600387901b1c1916600186901b178355610ae9565b600083815260209020601f19861690835b82811015610ac05786850135825560209485019460019092019101610aa0565b5086821015610add5760001960f88860031b161c19848701351681555b505060018560011b0183555b5050505050565b604081526000610b046040830185876109dc565b905082602083015294935050505056fea2646970667358221220edcc7c47f5854dcea43b489b9fd990175223400b28f8f186664b4bd090f3585064736f6c63430008140033",
}

var IdentityRegistryABI = IdentityRegistryMetaData.ABI

var IdentityRegistryBin = IdentityRegistryMetaData.Bin

func DeployIdentityRegistry(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *IdentityRegistry, error) {
	parsed, err := IdentityRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(IdentityRegistryBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &IdentityRegistry{IdentityRegistryCaller: IdentityRegistryCaller{contract: contract}, IdentityRegistryTransactor: IdentityRegistryTransactor{contract: contract}, IdentityRegistryFilterer: IdentityRegistryFilterer{contract: contract}}, nil
}

type IdentityRegistry struct {
	IdentityRegistryCaller
	IdentityRegistryTransactor
	IdentityRegistryFilterer
}

type IdentityRegistryCaller struct {
	contract *bind.BoundContract
}

type IdentityRegistryTransactor struct {
	contract *bind.BoundContract
}

type IdentityRegistryFilterer struct {
	contract *bind.BoundContract
}

type IdentityRegistrySession struct {
	Contract     *IdentityRegistry
	CallOpts     bind.CallOpts
	TransactOpts bind.TransactOpts
}

type IdentityRegistryCallerSession struct {
	Contract *IdentityRegistryCaller
	CallOpts bind.CallOpts
}

type IdentityRegistryTransactorSession struct {
	Contract     *IdentityRegistryTransactor
	TransactOpts bind.TransactOpts
}

type IdentityRegistryRaw struct {
	Contract *IdentityRegistry
}

type IdentityRegistryCallerRaw struct {
	Contract *IdentityRegistryCaller
}

type IdentityRegistryTransactorRaw struct {
	Contract *IdentityRegistryTransactor
}

func NewIdentityRegistry(address common.Address, backend bind.ContractBackend) (*IdentityRegistry, error) {
	contract, err := bindIdentityRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistry{IdentityRegistryCaller: IdentityRegistryCaller{contract: contract}, IdentityRegistryTransactor: IdentityRegistryTransactor{contract: contract}, IdentityRegistryFilterer: IdentityRegistryFilterer{contract: contract}}, nil
}

func NewIdentityRegistryCaller(address common.Address, caller bind.ContractCaller) (*IdentityRegistryCaller, error) {
	contract, err := bindIdentityRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryCaller{contract: contract}, nil
}

func NewIdentityRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*IdentityRegistryTransactor, error) {
	contract, err := bindIdentityRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryTransactor{contract: contract}, nil
}

func NewIdentityRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*IdentityRegistryFilterer, error) {
	contract, err := bindIdentityRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryFilterer{contract: contract}, nil
}

func bindIdentityRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IdentityRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

func (_IdentityRegistry *IdentityRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IdentityRegistry.Contract.IdentityRegistryCaller.contract.Call(opts, result, method, params...)
}

func (_IdentityRegistry *IdentityRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.IdentityRegistryTransactor.contract.Transfer(opts)
}

func (_IdentityRegistry *IdentityRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.IdentityRegistryTransactor.contract.Transact(opts, method, params...)
}

func (_IdentityRegistry *IdentityRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IdentityRegistry.Contract.contract.Call(opts, result, method, params...)
}

func (_IdentityRegistry *IdentityRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.contract.Transfer(opts)
}

func (_IdentityRegistry *IdentityRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.contract.Transact(opts, method, params...)
}

func (_IdentityRegistry *IdentityRegistryCaller) ROLEDRIVER(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _IdentityRegistry.contract.Call(opts, &out, "ROLE_DRIVER")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

func (_IdentityRegistry *IdentityRegistrySession) ROLEDRIVER() (uint8, error) {
	return _IdentityRegistry.Contract.ROLEDRIVER(&_IdentityRegistry.CallOpts)
}

func (_IdentityRegistry *IdentityRegistryCallerSession) ROLEDRIVER() (uint8, error) {
	return _IdentityRegistry.Contract.ROLEDRIVER(&_IdentityRegistry.CallOpts)
}

func (_IdentityRegistry *IdentityRegistryCaller) ROLEPASSENGER(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _IdentityRegistry.contract.Call(opts, &out, "ROLE_PASSENGER")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

func (_IdentityRegistry *IdentityRegistrySession) ROLEPASSENGER() (uint8, error) {
	return _IdentityRegistry.Contract.ROLEPASSENGER(&_IdentityRegistry.CallOpts)
}

func (_IdentityRegistry *IdentityRegistryCallerSession) ROLEPASSENGER() (uint8, error) {
	return _IdentityRegistry.Contract.ROLEPASSENGER(&_IdentityRegistry.CallOpts)
}

func (_IdentityRegistry *IdentityRegistryCaller) GetIdentity(opts *bind.CallOpts, wallet common.Address) (IdentityRegistryIdentity, error) {
	var out []interface{}
	err := _IdentityRegistry.contract.Call(opts, &out, "getIdentity", wallet)

	if err != nil {
		return *new(IdentityRegistryIdentity), err
	}

	out0 := *abi.ConvertType(out[0], new(IdentityRegistryIdentity)).(*IdentityRegistryIdentity)

	return out0, err

}

func (_IdentityRegistry *IdentityRegistrySession) GetIdentity(wallet common.Address) (IdentityRegistryIdentity, error) {
	return _IdentityRegistry.Contract.GetIdentity(&_IdentityRegistry.CallOpts, wallet)
}

func (_IdentityRegistry *IdentityRegistryCallerSession) GetIdentity(wallet common.Address) (IdentityRegistryIdentity, error) {
	return _IdentityRegistry.Contract.GetIdentity(&_IdentityRegistry.CallOpts, wallet)
}

func (_IdentityRegistry *IdentityRegistryCaller) IsRegistered(opts *bind.CallOpts, wallet common.Address) (bool, error) {
	var out []interface{}
	err := _IdentityRegistry.contract.Call(opts, &out, "isRegistered", wallet)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

func (_IdentityRegistry *IdentityRegistrySession) IsRegistered(wallet common.Address) (bool, error) {
	return _IdentityRegistry.Contract.IsRegistered(&_IdentityRegistry.CallOpts, wallet)
}

func (_IdentityRegistry *IdentityRegistryCallerSession) IsRegistered(wallet common.Address) (bool, error) {
	return _IdentityRegistry.Contract.IsRegistered(&_IdentityRegistry.CallOpts, wallet)
}

func (_IdentityRegistry *IdentityRegistryCaller) ResolveWallet(opts *bind.CallOpts, identityHash [32]byte) (common.Address, error) {
	var out []interface{}
	err := _IdentityRegistry.contract.Call(opts, &out, "resolveWallet", identityHash)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

func (_IdentityRegistry *IdentityRegistrySession) ResolveWallet(identityHash [32]byte) (common.Address, error) {
	return _IdentityRegistry.Contract.ResolveWallet(&_IdentityRegistry.CallOpts, identityHash)
}

func (_IdentityRegistry *IdentityRegistryCallerSession) ResolveWallet(identityHash [32]byte) (common.Address, error) {
	return _IdentityRegistry.Contract.ResolveWallet(&_IdentityRegistry.CallOpts, identityHash)
}

func (_IdentityRegistry *IdentityRegistryTransactor) Register(opts *bind.TransactOpts, identityHash [32]byte, companyId string, role uint8) (*types.Transaction, error) {
	return _IdentityRegistry.contract.Transact(opts, "register", identityHash, companyId, role)
}

func (_IdentityRegistry *IdentityRegistrySession) Register(identityHash [32]byte, companyId string, role uint8) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.Register(&_IdentityRegistry.TransactOpts, identityHash, companyId, role)
}

func (_IdentityRegistry *IdentityRegistryTransactorSession) Register(identityHash [32]byte, companyId string, role uint8) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.Register(&_IdentityRegistry.TransactOpts, identityHash, companyId, role)
}

func (_IdentityRegistry *IdentityRegistryTransactor) UpdateCompany(opts *bind.TransactOpts, newCompanyId string) (*types.Transaction, error) {
	return _IdentityRegistry.contract.Transact(opts, "updateCompany", newCompanyId)
}

func (_IdentityRegistry *IdentityRegistrySession) UpdateCompany(newCompanyId string) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.UpdateCompany(&_IdentityRegistry.TransactOpts, newCompanyId)
}

func (_IdentityRegistry *IdentityRegistryTransactorSession) UpdateCompany(newCompanyId string) (*types.Transaction, error) {
	return _IdentityRegistry.Contract.UpdateCompany(&_IdentityRegistry.TransactOpts, newCompanyId)
}

type IdentityRegistryCompanyUpdatedIterator struct {
	Event *IdentityRegistryCompanyUpdated

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *IdentityRegistryCompanyUpdatedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IdentityRegistryCompanyUpdated)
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
		it.Event = new(IdentityRegistryCompanyUpdated)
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

func (it *IdentityRegistryCompanyUpdatedIterator) Error() error {
	return it.fail
}

func (it *IdentityRegistryCompanyUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type IdentityRegistryCompanyUpdated struct {
	Wallet       common.Address
	NewCompanyId string
	Timestamp    *big.Int
	Raw          types.Log
}

func (_IdentityRegistry *IdentityRegistryFilterer) FilterCompanyUpdated(opts *bind.FilterOpts, wallet []common.Address) (*IdentityRegistryCompanyUpdatedIterator, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _IdentityRegistry.contract.FilterLogs(opts, "CompanyUpdated", walletRule)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryCompanyUpdatedIterator{contract: _IdentityRegistry.contract, event: "CompanyUpdated", logs: logs, sub: sub}, nil
}

func (_IdentityRegistry *IdentityRegistryFilterer) WatchCompanyUpdated(opts *bind.WatchOpts, sink chan<- *IdentityRegistryCompanyUpdated, wallet []common.Address) (event.Subscription, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _IdentityRegistry.contract.WatchLogs(opts, "CompanyUpdated", walletRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(IdentityRegistryCompanyUpdated)
				if err := _IdentityRegistry.contract.UnpackLog(event, "CompanyUpdated", log); err != nil {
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

func (_IdentityRegistry *IdentityRegistryFilterer) ParseCompanyUpdated(log types.Log) (*IdentityRegistryCompanyUpdated, error) {
	event := new(IdentityRegistryCompanyUpdated)
	if err := _IdentityRegistry.contract.UnpackLog(event, "CompanyUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type IdentityRegistryIdentityRegisteredIterator struct {
	Event *IdentityRegistryIdentityRegistered

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *IdentityRegistryIdentityRegisteredIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IdentityRegistryIdentityRegistered)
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
		it.Event = new(IdentityRegistryIdentityRegistered)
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

func (it *IdentityRegistryIdentityRegisteredIterator) Error() error {
	return it.fail
}

func (it *IdentityRegistryIdentityRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type IdentityRegistryIdentityRegistered struct {
	Wallet       common.Address
	IdentityHash [32]byte
	CompanyId    string
	Role         uint8
	Timestamp    *big.Int
	Raw          types.Log
}

func (_IdentityRegistry *IdentityRegistryFilterer) FilterIdentityRegistered(opts *bind.FilterOpts, wallet []common.Address, identityHash [][32]byte) (*IdentityRegistryIdentityRegisteredIterator, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}
	var identityHashRule []interface{}
	for _, identityHashItem := range identityHash {
		identityHashRule = append(identityHashRule, identityHashItem)
	}

	logs, sub, err := _IdentityRegistry.contract.FilterLogs(opts, "IdentityRegistered", walletRule, identityHashRule)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryIdentityRegisteredIterator{contract: _IdentityRegistry.contract, event: "IdentityRegistered", logs: logs, sub: sub}, nil
}

func (_IdentityRegistry *IdentityRegistryFilterer) WatchIdentityRegistered(opts *bind.WatchOpts, sink chan<- *IdentityRegistryIdentityRegistered, wallet []common.Address, identityHash [][32]byte) (event.Subscription, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}
	var identityHashRule []interface{}
	for _, identityHashItem := range identityHash {
		identityHashRule = append(identityHashRule, identityHashItem)
	}

	logs, sub, err := _IdentityRegistry.contract.WatchLogs(opts, "IdentityRegistered", walletRule, identityHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(IdentityRegistryIdentityRegistered)
				if err := _IdentityRegistry.contract.UnpackLog(event, "IdentityRegistered", log); err != nil {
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

func (_IdentityRegistry *IdentityRegistryFilterer) ParseIdentityRegistered(log types.Log) (*IdentityRegistryIdentityRegistered, error) {
	event := new(IdentityRegistryIdentityRegistered)
	if err := _IdentityRegistry.contract.UnpackLog(event, "IdentityRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
