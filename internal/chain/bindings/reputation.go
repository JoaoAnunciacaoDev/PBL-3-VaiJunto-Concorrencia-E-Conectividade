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

type VaiJuntoReputationReputationRecord struct {
	Id           *big.Int
	ItineraryId  [32]byte
	SegmentIndex *big.Int
	Author       common.Address
	Target       common.Address
	RecordType   uint8
	Score        uint8
	Comment      string
	Timestamp    *big.Int
}

type VaiJuntoReputationReputationSummary struct {
	TotalRatings         *big.Int
	ScoreSum             *big.Int
	NoShowCount          *big.Int
	LateCancelledCount   *big.Int
	ComplaintCount       *big.Int
	DriverCancelledCount *big.Int
}

var VaiJuntoReputationMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"escrow\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"fileComplaint\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"comment\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getRecordCount\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRecords\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple[]\",\"internalType\":\"structVaiJuntoReputation.ReputationRecord[]\",\"components\":[{\"name\":\"id\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"author\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recordType\",\"type\":\"uint8\",\"internalType\":\"enumVaiJuntoReputation.RecordType\"},{\"name\":\"score\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"comment\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getSummary\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structVaiJuntoReputation.ReputationSummary\",\"components\":[{\"name\":\"totalRatings\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"scoreSum\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"noShowCount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"lateCancelledCount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"complaintCount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"driverCancelledCount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nextRecordId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"rateDriver\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"score\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"comment\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ratePassenger\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"score\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"comment\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"recordSystemEvent\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"author\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recordType\",\"type\":\"uint8\",\"internalType\":\"enumVaiJuntoReputation.RecordType\"},{\"name\":\"comment\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"recordedAction\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setEscrow\",\"inputs\":[{\"name\":\"_escrow\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"EscrowUpdated\",\"inputs\":[{\"name\":\"escrow\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ReputationRecorded\",\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"target\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"author\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recordType\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumVaiJuntoReputation.RecordType\"},{\"name\":\"score\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"comment\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
	Bin: "0x6080604052600160025534801561001557600080fd5b50600080546001600160a01b03191633179055611969806100376000396000f3fe608060405234801561001057600080fd5b50600436106100b45760003560e01c8063a0076e8411610071578063a0076e84146101be578063c10c3546146101de578063c490d3e3146101f1578063caa406d114610224578063dbde207d14610237578063e2fdcc171461024057600080fd5b80630afab4ab146100b95780633c57df59146100ce5780633f733e48146100e1578063582143081461014957806365247c81146101805780638da5cb5b14610193575b600080fd5b6100cc6100c7366004611365565b610253565b005b6100cc6100dc3660046113e4565b610533565b6100f46100ef366004611415565b61086d565b6040516101409190600060c082019050825182526020830151602083015260408301516040830152606083015160608301526080830151608083015260a083015160a083015292915050565b60405180910390f35b610172610157366004611415565b6001600160a01b031660009081526003602052604090205490565b604051908152602001610140565b6100cc61018e366004611365565b610907565b6000546101a6906001600160a01b031681565b6040516001600160a01b039091168152602001610140565b6101d16101cc366004611415565b610bda565b60405161014091906114b7565b6100cc6101ec366004611415565b610d77565b6102146101ff3660046115a1565b60056020526000908152604090205460ff1681565b6040519015158152602001610140565b6100cc6102323660046115ba565b610e4f565b61017260025481565b6001546101a6906001600160a01b031681565b6001546001600160a01b03166102845760405162461bcd60e51b815260040161027b9061164d565b60405180910390fd5b60018360ff161015801561029c575060058360ff1611155b6102dc5760405162461bcd60e51b815260206004820152601160248201527053636f7265206d75737420626520312d3560781b604482015260640161027b565b60015460405163fb461b2f60e01b81526004810187905260248101869052600091829182916001600160a01b03169063fb461b2f90604401608060405180830381865afa158015610331573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906103559190611675565b9350509250925060006001600160a01b0316836001600160a01b03161415801561038757506001600160a01b03821615155b6103a35760405162461bcd60e51b815260040161027b906116d4565b336001600160a01b038416146103fb5760405162461bcd60e51b815260206004820152601860248201527f4f6e6c79206974696e65726172792070617373656e6765720000000000000000604482015260640161027b565b60ff81166001146104465760405162461bcd60e51b815260206004820152601560248201527414d959db595b9d081b9bdd0818dbdb5c1b195d1959605a1b604482015260640161027b565b60008888338360405160200161045f9493929190611701565b60408051601f1981840301815291815281516020928301206000818152600590935291205490915060ff16156104c75760405162461bcd60e51b815260206004820152600d60248201526c105b1c9958591e481c985d1959609a1b604482015260640161027b565b6000818152600560209081526040808320805460ff191660011790558051601f8901839004830281018301909152878152610528928c928c923392899290918e918e908e9081908401838280828437600092019190915250610fdc92505050565b505050505050505050565b6001546001600160a01b031661055b5760405162461bcd60e51b815260040161027b9061164d565b8061059b5760405162461bcd60e51b815260206004820152601060248201526f10dbdb5b595b9d081c995c5d5a5c995960821b604482015260640161027b565b6001600160a01b038316158015906105bc57506001600160a01b0383163314155b6105f95760405162461bcd60e51b815260206004820152600e60248201526d125b9d985b1a59081d185c99d95d60921b604482015260640161027b565b60015460405163fb461b2f60e01b8152600481018790526024810186905260009182916001600160a01b039091169063fb461b2f90604401608060405180830381865afa15801561064e573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906106729190611675565b509193509150506001600160a01b0382161580159061069957506001600160a01b03811615155b6106b55760405162461bcd60e51b815260040161027b906116d4565b6000336001600160a01b0384161480156106e05750816001600160a01b0316866001600160a01b0316145b8061070f5750336001600160a01b03831614801561070f5750826001600160a01b0316866001600160a01b0316145b9050806107555760405162461bcd60e51b815260206004820152601460248201527304e6f20747269702072656c6174696f6e736869760641b604482015260640161027b565b6040805160208082018b90528183018a90526bffffffffffffffffffffffff1933606090811b8216818501528a901b166074830152600160fa1b60888301528251606981840301815260899092018352815191810191909120600081815260059092529190205460ff161561080c5760405162461bcd60e51b815260206004820152601760248201527f436f6d706c61696e7420616c72656164792066696c6564000000000000000000604482015260640161027b565b6000818152600560209081526040808320805460ff191660011790558051601f8901839004830281018301909152878152610528928c928c9233928d92600492908e908e9081908401838280828437600092019190915250610fdc92505050565b6108a66040518060c001604052806000815260200160008152602001600081526020016000815260200160008152602001600081525090565b506001600160a01b0316600090815260046020818152604092839020835160c081018552815481526001820154928101929092526002810154938201939093526003830154606082015290820154608082015260059091015460a082015290565b6001546001600160a01b031661092f5760405162461bcd60e51b815260040161027b9061164d565b60018360ff1610158015610947575060058360ff1611155b6109875760405162461bcd60e51b815260206004820152601160248201527053636f7265206d75737420626520312d3560781b604482015260640161027b565b60015460405163fb461b2f60e01b81526004810187905260248101869052600091829182916001600160a01b03169063fb461b2f90604401608060405180830381865afa1580156109dc573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610a009190611675565b9350509250925060006001600160a01b0316836001600160a01b031614158015610a3257506001600160a01b03821615155b610a4e5760405162461bcd60e51b815260040161027b906116d4565b336001600160a01b03831614610a9c5760405162461bcd60e51b815260206004820152601360248201527227b7363c9039b2b3b6b2b73a10323934bb32b960691b604482015260640161027b565b60ff811660011480610ab1575060ff81166002145b610af45760405162461bcd60e51b815260206004820152601460248201527314d959db595b9d081b9bdd08199a5b9a5cda195960621b604482015260640161027b565b60008888336001604051602001610b0e9493929190611701565b60408051601f1981840301815291815281516020928301206000818152600590935291205490915060ff1615610b765760405162461bcd60e51b815260206004820152600d60248201526c105b1c9958591e481c985d1959609a1b604482015260640161027b565b600081815260056020908152604091829020805460ff191660019081179091558251601f8901839004830281018301909352878352610528928c928c9233928a928e91908e908e9081908401838280828437600092019190915250610fdc92505050565b6001600160a01b0381166000908152600360209081526040808320805482518185028101850190935280835260609492939192909184015b82821015610d6c5760008481526020908190206040805161012081018252600786029092018054835260018101549383019390935260028301549082015260038201546001600160a01b0390811660608301526004830154908116608083015290919060a0830190600160a01b900460ff166005811115610c9557610c95611439565b6005811115610ca657610ca6611439565b81526004820154600160a81b900460ff166020820152600582018054604090920191610cd19061173b565b80601f0160208091040260200160405190810160405280929190818152602001828054610cfd9061173b565b8015610d4a5780601f10610d1f57610100808354040283529160200191610d4a565b820191906000526020600020905b815481529060010190602001808311610d2d57829003601f168201915b5050505050815260200160068201548152505081526020019060010190610c12565b505050509050919050565b6000546001600160a01b03163314610dbe5760405162461bcd60e51b815260206004820152600a60248201526927b7363c9037bbb732b960b11b604482015260640161027b565b6001600160a01b038116610e055760405162461bcd60e51b815260206004820152600e60248201526d496e76616c696420657363726f7760901b604482015260640161027b565b600180546001600160a01b0319166001600160a01b0383169081179091556040517f43ab431641dd45dd0661cad4b820e826d7c526af92e3121e1242d721f82ab3ad90600090a250565b6001546001600160a01b031633148015610e7357506001546001600160a01b031615155b610ead5760405162461bcd60e51b815260206004820152600b60248201526a4f6e6c7920657363726f7760a81b604482015260640161027b565b6001600160a01b038416610ef45760405162461bcd60e51b815260206004820152600e60248201526d125b9d985b1a59081d185c99d95d60921b604482015260640161027b565b6002836005811115610f0857610f08611439565b1480610f2557506003836005811115610f2357610f23611439565b145b80610f4157506005836005811115610f3f57610f3f611439565b145b610f8d5760405162461bcd60e51b815260206004820152601a60248201527f496e76616c69642073797374656d207265636f72642074797065000000000000604482015260640161027b565b610fd38787878787600088888080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250610fdc92505050565b50505050505050565b6002805460009182610fed8361178b565b91905055905060036000866001600160a01b03166001600160a01b031681526020019081526020016000206040518061012001604052808381526020018a8152602001898152602001886001600160a01b03168152602001876001600160a01b0316815260200186600581111561106657611066611439565b815260ff8616602080830191909152604080830187905242606093840152845460018082018755600096875295839020855160079092020190815591840151948201949094559282015160028401558101516003830180546001600160a01b03199081166001600160a01b0393841617909155608083015160048501805492831691909316908117835560a084015193949392916001600160a81b03191617600160a01b83600581111561111c5761111c611439565b021790555060c082015160048201805460ff909216600160a81b0260ff60a81b1990921691909117905560e0820151600582019061115a9082611809565b5061010091909101516006909101556001600160a01b03851660009081526004602052604081209085600581111561119457611194611439565b14806111b1575060018560058111156111af576111af611439565b145b156111f45760018160000160008282546111cb91906118c9565b925050819055508360ff168160010160008282546111e991906118c9565b909155506112b29050565b600285600581111561120857611208611439565b036112225760018160020160008282546111e991906118c9565b600385600581111561123657611236611439565b036112505760018160030160008282546111e991906118c9565b600485600581111561126457611264611439565b0361127e5760018160040160008282546111e991906118c9565b600585600581111561129257611292611439565b036112b25760018160050160008282546112ac91906118c9565b90915550505b856001600160a01b031689837f3827f15af16a9d9b64fce3904bc8fa92333f612ead616250a0afc923ace3a0d38b8b8a8a8a426040516112f7969594939291906118e2565b60405180910390a4505050505050505050565b60ff8116811461131957600080fd5b50565b60008083601f84011261132e57600080fd5b50813567ffffffffffffffff81111561134657600080fd5b60208301915083602082850101111561135e57600080fd5b9250929050565b60008060008060006080868803121561137d57600080fd5b853594506020860135935060408601356113968161130a565b9250606086013567ffffffffffffffff8111156113b257600080fd5b6113be8882890161131c565b969995985093965092949392505050565b6001600160a01b038116811461131957600080fd5b6000806000806000608086880312156113fc57600080fd5b85359450602086013593506040860135611396816113cf565b60006020828403121561142757600080fd5b8135611432816113cf565b9392505050565b634e487b7160e01b600052602160045260246000fd5b6006811061146d57634e487b7160e01b600052602160045260246000fd5b9052565b6000815180845260005b818110156114975760208185018101518683018201520161147b565b506000602082860101526020601f19601f83011685010191505092915050565b60006020808301818452808551808352604092508286019150828160051b87010184880160005b8381101561159357603f1989840301855281516101208151855288820151898601528782015188860152606080830151611522828801826001600160a01b03169052565b50506080828101516001600160a01b03169086015260a0808301516115498288018261144f565b505060c08281015160ff169086015260e08083015181870183905261157083880182611471565b6101009485015197909401969096525050948701949250908601906001016114de565b509098975050505050505050565b6000602082840312156115b357600080fd5b5035919050565b600080600080600080600060c0888a0312156115d557600080fd5b873596506020880135955060408801356115ee816113cf565b945060608801356115fe816113cf565b935060808801356006811061161257600080fd5b925060a088013567ffffffffffffffff81111561162e57600080fd5b61163a8a828b0161131c565b989b979a50959850939692959293505050565b6020808252600e908201526d115cd8dc9bddc81b9bdd081cd95d60921b604082015260600190565b6000806000806080858703121561168b57600080fd5b8451611696816113cf565b60208601519094506116a7816113cf565b60408601519093506116b88161130a565b60608601519092506116c98161130a565b939692955090935050565b602080825260139082015272125d1a5b995c985c9e481b9bdd08199bdd5b99606a1b604082015260600190565b938452602084019290925260601b6bffffffffffffffffffffffff1916604083015260f81b6001600160f81b031916605482015260550190565b600181811c9082168061174f57607f821691505b60208210810361176f57634e487b7160e01b600052602260045260246000fd5b50919050565b634e487b7160e01b600052601160045260246000fd5b60006001820161179d5761179d611775565b5060010190565b634e487b7160e01b600052604160045260246000fd5b601f82111561180457600081815260208120601f850160051c810160208610156117e15750805b601f850160051c820191505b81811015611800578281556001016117ed565b5050505b505050565b815167ffffffffffffffff811115611823576118236117a4565b61183781611831845461173b565b846117ba565b602080601f83116001811461186c57600084156118545750858301515b600019600386901b1c1916600185901b178555611800565b600085815260208120601f198616915b8281101561189b5788860151825594840194600190910190840161187c565b50858210156118b95787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b808201808211156118dc576118dc611775565b92915050565b8681526001600160a01b0386166020820152611901604082018661144f565b60ff8416606082015260c06080820152600061192060c0830185611471565b90508260a083015297965050505050505056fea26469706673582212200d44758c820da3649c20a9489d671a5e59903ee8b7ba87768381c32cac1627da64736f6c63430008140033",
}

var VaiJuntoReputationABI = VaiJuntoReputationMetaData.ABI

var VaiJuntoReputationBin = VaiJuntoReputationMetaData.Bin

func DeployVaiJuntoReputation(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *VaiJuntoReputation, error) {
	parsed, err := VaiJuntoReputationMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VaiJuntoReputationBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VaiJuntoReputation{VaiJuntoReputationCaller: VaiJuntoReputationCaller{contract: contract}, VaiJuntoReputationTransactor: VaiJuntoReputationTransactor{contract: contract}, VaiJuntoReputationFilterer: VaiJuntoReputationFilterer{contract: contract}}, nil
}

type VaiJuntoReputation struct {
	VaiJuntoReputationCaller
	VaiJuntoReputationTransactor
	VaiJuntoReputationFilterer
}

type VaiJuntoReputationCaller struct {
	contract *bind.BoundContract
}

type VaiJuntoReputationTransactor struct {
	contract *bind.BoundContract
}

type VaiJuntoReputationFilterer struct {
	contract *bind.BoundContract
}

type VaiJuntoReputationSession struct {
	Contract     *VaiJuntoReputation
	CallOpts     bind.CallOpts
	TransactOpts bind.TransactOpts
}

type VaiJuntoReputationCallerSession struct {
	Contract *VaiJuntoReputationCaller
	CallOpts bind.CallOpts
}

type VaiJuntoReputationTransactorSession struct {
	Contract     *VaiJuntoReputationTransactor
	TransactOpts bind.TransactOpts
}

type VaiJuntoReputationRaw struct {
	Contract *VaiJuntoReputation
}

type VaiJuntoReputationCallerRaw struct {
	Contract *VaiJuntoReputationCaller
}

type VaiJuntoReputationTransactorRaw struct {
	Contract *VaiJuntoReputationTransactor
}

func NewVaiJuntoReputation(address common.Address, backend bind.ContractBackend) (*VaiJuntoReputation, error) {
	contract, err := bindVaiJuntoReputation(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputation{VaiJuntoReputationCaller: VaiJuntoReputationCaller{contract: contract}, VaiJuntoReputationTransactor: VaiJuntoReputationTransactor{contract: contract}, VaiJuntoReputationFilterer: VaiJuntoReputationFilterer{contract: contract}}, nil
}

func NewVaiJuntoReputationCaller(address common.Address, caller bind.ContractCaller) (*VaiJuntoReputationCaller, error) {
	contract, err := bindVaiJuntoReputation(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputationCaller{contract: contract}, nil
}

func NewVaiJuntoReputationTransactor(address common.Address, transactor bind.ContractTransactor) (*VaiJuntoReputationTransactor, error) {
	contract, err := bindVaiJuntoReputation(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputationTransactor{contract: contract}, nil
}

func NewVaiJuntoReputationFilterer(address common.Address, filterer bind.ContractFilterer) (*VaiJuntoReputationFilterer, error) {
	contract, err := bindVaiJuntoReputation(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputationFilterer{contract: contract}, nil
}

func bindVaiJuntoReputation(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VaiJuntoReputationMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

func (_VaiJuntoReputation *VaiJuntoReputationRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoReputation.Contract.VaiJuntoReputationCaller.contract.Call(opts, result, method, params...)
}

func (_VaiJuntoReputation *VaiJuntoReputationRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.VaiJuntoReputationTransactor.contract.Transfer(opts)
}

func (_VaiJuntoReputation *VaiJuntoReputationRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.VaiJuntoReputationTransactor.contract.Transact(opts, method, params...)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoReputation.Contract.contract.Call(opts, result, method, params...)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.contract.Transfer(opts)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.contract.Transact(opts, method, params...)
}

func (_VaiJuntoReputation *VaiJuntoReputationCaller) Escrow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoReputation.contract.Call(opts, &out, "escrow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

func (_VaiJuntoReputation *VaiJuntoReputationSession) Escrow() (common.Address, error) {
	return _VaiJuntoReputation.Contract.Escrow(&_VaiJuntoReputation.CallOpts)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerSession) Escrow() (common.Address, error) {
	return _VaiJuntoReputation.Contract.Escrow(&_VaiJuntoReputation.CallOpts)
}

func (_VaiJuntoReputation *VaiJuntoReputationCaller) GetRecordCount(opts *bind.CallOpts, user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoReputation.contract.Call(opts, &out, "getRecordCount", user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

func (_VaiJuntoReputation *VaiJuntoReputationSession) GetRecordCount(user common.Address) (*big.Int, error) {
	return _VaiJuntoReputation.Contract.GetRecordCount(&_VaiJuntoReputation.CallOpts, user)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerSession) GetRecordCount(user common.Address) (*big.Int, error) {
	return _VaiJuntoReputation.Contract.GetRecordCount(&_VaiJuntoReputation.CallOpts, user)
}

func (_VaiJuntoReputation *VaiJuntoReputationCaller) GetRecords(opts *bind.CallOpts, user common.Address) ([]VaiJuntoReputationReputationRecord, error) {
	var out []interface{}
	err := _VaiJuntoReputation.contract.Call(opts, &out, "getRecords", user)

	if err != nil {
		return *new([]VaiJuntoReputationReputationRecord), err
	}

	out0 := *abi.ConvertType(out[0], new([]VaiJuntoReputationReputationRecord)).(*[]VaiJuntoReputationReputationRecord)

	return out0, err

}

func (_VaiJuntoReputation *VaiJuntoReputationSession) GetRecords(user common.Address) ([]VaiJuntoReputationReputationRecord, error) {
	return _VaiJuntoReputation.Contract.GetRecords(&_VaiJuntoReputation.CallOpts, user)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerSession) GetRecords(user common.Address) ([]VaiJuntoReputationReputationRecord, error) {
	return _VaiJuntoReputation.Contract.GetRecords(&_VaiJuntoReputation.CallOpts, user)
}

func (_VaiJuntoReputation *VaiJuntoReputationCaller) GetSummary(opts *bind.CallOpts, user common.Address) (VaiJuntoReputationReputationSummary, error) {
	var out []interface{}
	err := _VaiJuntoReputation.contract.Call(opts, &out, "getSummary", user)

	if err != nil {
		return *new(VaiJuntoReputationReputationSummary), err
	}

	out0 := *abi.ConvertType(out[0], new(VaiJuntoReputationReputationSummary)).(*VaiJuntoReputationReputationSummary)

	return out0, err

}

func (_VaiJuntoReputation *VaiJuntoReputationSession) GetSummary(user common.Address) (VaiJuntoReputationReputationSummary, error) {
	return _VaiJuntoReputation.Contract.GetSummary(&_VaiJuntoReputation.CallOpts, user)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerSession) GetSummary(user common.Address) (VaiJuntoReputationReputationSummary, error) {
	return _VaiJuntoReputation.Contract.GetSummary(&_VaiJuntoReputation.CallOpts, user)
}

func (_VaiJuntoReputation *VaiJuntoReputationCaller) NextRecordId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoReputation.contract.Call(opts, &out, "nextRecordId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

func (_VaiJuntoReputation *VaiJuntoReputationSession) NextRecordId() (*big.Int, error) {
	return _VaiJuntoReputation.Contract.NextRecordId(&_VaiJuntoReputation.CallOpts)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerSession) NextRecordId() (*big.Int, error) {
	return _VaiJuntoReputation.Contract.NextRecordId(&_VaiJuntoReputation.CallOpts)
}

func (_VaiJuntoReputation *VaiJuntoReputationCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoReputation.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

func (_VaiJuntoReputation *VaiJuntoReputationSession) Owner() (common.Address, error) {
	return _VaiJuntoReputation.Contract.Owner(&_VaiJuntoReputation.CallOpts)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerSession) Owner() (common.Address, error) {
	return _VaiJuntoReputation.Contract.Owner(&_VaiJuntoReputation.CallOpts)
}

func (_VaiJuntoReputation *VaiJuntoReputationCaller) RecordedAction(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _VaiJuntoReputation.contract.Call(opts, &out, "recordedAction", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

func (_VaiJuntoReputation *VaiJuntoReputationSession) RecordedAction(arg0 [32]byte) (bool, error) {
	return _VaiJuntoReputation.Contract.RecordedAction(&_VaiJuntoReputation.CallOpts, arg0)
}

func (_VaiJuntoReputation *VaiJuntoReputationCallerSession) RecordedAction(arg0 [32]byte) (bool, error) {
	return _VaiJuntoReputation.Contract.RecordedAction(&_VaiJuntoReputation.CallOpts, arg0)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactor) FileComplaint(opts *bind.TransactOpts, itineraryId [32]byte, segmentIndex *big.Int, target common.Address, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.contract.Transact(opts, "fileComplaint", itineraryId, segmentIndex, target, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationSession) FileComplaint(itineraryId [32]byte, segmentIndex *big.Int, target common.Address, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.FileComplaint(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, target, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactorSession) FileComplaint(itineraryId [32]byte, segmentIndex *big.Int, target common.Address, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.FileComplaint(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, target, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactor) RateDriver(opts *bind.TransactOpts, itineraryId [32]byte, segmentIndex *big.Int, score uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.contract.Transact(opts, "rateDriver", itineraryId, segmentIndex, score, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationSession) RateDriver(itineraryId [32]byte, segmentIndex *big.Int, score uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.RateDriver(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, score, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactorSession) RateDriver(itineraryId [32]byte, segmentIndex *big.Int, score uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.RateDriver(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, score, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactor) RatePassenger(opts *bind.TransactOpts, itineraryId [32]byte, segmentIndex *big.Int, score uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.contract.Transact(opts, "ratePassenger", itineraryId, segmentIndex, score, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationSession) RatePassenger(itineraryId [32]byte, segmentIndex *big.Int, score uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.RatePassenger(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, score, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactorSession) RatePassenger(itineraryId [32]byte, segmentIndex *big.Int, score uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.RatePassenger(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, score, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactor) RecordSystemEvent(opts *bind.TransactOpts, itineraryId [32]byte, segmentIndex *big.Int, author common.Address, target common.Address, recordType uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.contract.Transact(opts, "recordSystemEvent", itineraryId, segmentIndex, author, target, recordType, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationSession) RecordSystemEvent(itineraryId [32]byte, segmentIndex *big.Int, author common.Address, target common.Address, recordType uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.RecordSystemEvent(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, author, target, recordType, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactorSession) RecordSystemEvent(itineraryId [32]byte, segmentIndex *big.Int, author common.Address, target common.Address, recordType uint8, comment string) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.RecordSystemEvent(&_VaiJuntoReputation.TransactOpts, itineraryId, segmentIndex, author, target, recordType, comment)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactor) SetEscrow(opts *bind.TransactOpts, _escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoReputation.contract.Transact(opts, "setEscrow", _escrow)
}

func (_VaiJuntoReputation *VaiJuntoReputationSession) SetEscrow(_escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.SetEscrow(&_VaiJuntoReputation.TransactOpts, _escrow)
}

func (_VaiJuntoReputation *VaiJuntoReputationTransactorSession) SetEscrow(_escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoReputation.Contract.SetEscrow(&_VaiJuntoReputation.TransactOpts, _escrow)
}

type VaiJuntoReputationEscrowUpdatedIterator struct {
	Event *VaiJuntoReputationEscrowUpdated

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoReputationEscrowUpdatedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoReputationEscrowUpdated)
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
		it.Event = new(VaiJuntoReputationEscrowUpdated)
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

func (it *VaiJuntoReputationEscrowUpdatedIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoReputationEscrowUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoReputationEscrowUpdated struct {
	Escrow common.Address
	Raw    types.Log
}

func (_VaiJuntoReputation *VaiJuntoReputationFilterer) FilterEscrowUpdated(opts *bind.FilterOpts, escrow []common.Address) (*VaiJuntoReputationEscrowUpdatedIterator, error) {

	var escrowRule []interface{}
	for _, escrowItem := range escrow {
		escrowRule = append(escrowRule, escrowItem)
	}

	logs, sub, err := _VaiJuntoReputation.contract.FilterLogs(opts, "EscrowUpdated", escrowRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputationEscrowUpdatedIterator{contract: _VaiJuntoReputation.contract, event: "EscrowUpdated", logs: logs, sub: sub}, nil
}

func (_VaiJuntoReputation *VaiJuntoReputationFilterer) WatchEscrowUpdated(opts *bind.WatchOpts, sink chan<- *VaiJuntoReputationEscrowUpdated, escrow []common.Address) (event.Subscription, error) {

	var escrowRule []interface{}
	for _, escrowItem := range escrow {
		escrowRule = append(escrowRule, escrowItem)
	}

	logs, sub, err := _VaiJuntoReputation.contract.WatchLogs(opts, "EscrowUpdated", escrowRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoReputationEscrowUpdated)
				if err := _VaiJuntoReputation.contract.UnpackLog(event, "EscrowUpdated", log); err != nil {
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

func (_VaiJuntoReputation *VaiJuntoReputationFilterer) ParseEscrowUpdated(log types.Log) (*VaiJuntoReputationEscrowUpdated, error) {
	event := new(VaiJuntoReputationEscrowUpdated)
	if err := _VaiJuntoReputation.contract.UnpackLog(event, "EscrowUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoReputationReputationRecordedIterator struct {
	Event *VaiJuntoReputationReputationRecorded

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoReputationReputationRecordedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoReputationReputationRecorded)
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
		it.Event = new(VaiJuntoReputationReputationRecorded)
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

func (it *VaiJuntoReputationReputationRecordedIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoReputationReputationRecordedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoReputationReputationRecorded struct {
	Id           *big.Int
	ItineraryId  [32]byte
	SegmentIndex *big.Int
	Target       common.Address
	Author       common.Address
	RecordType   uint8
	Score        uint8
	Comment      string
	Timestamp    *big.Int
	Raw          types.Log
}

func (_VaiJuntoReputation *VaiJuntoReputationFilterer) FilterReputationRecorded(opts *bind.FilterOpts, id []*big.Int, itineraryId [][32]byte, target []common.Address) (*VaiJuntoReputationReputationRecordedIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}

	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _VaiJuntoReputation.contract.FilterLogs(opts, "ReputationRecorded", idRule, itineraryIdRule, targetRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputationReputationRecordedIterator{contract: _VaiJuntoReputation.contract, event: "ReputationRecorded", logs: logs, sub: sub}, nil
}

func (_VaiJuntoReputation *VaiJuntoReputationFilterer) WatchReputationRecorded(opts *bind.WatchOpts, sink chan<- *VaiJuntoReputationReputationRecorded, id []*big.Int, itineraryId [][32]byte, target []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}

	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _VaiJuntoReputation.contract.WatchLogs(opts, "ReputationRecorded", idRule, itineraryIdRule, targetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoReputationReputationRecorded)
				if err := _VaiJuntoReputation.contract.UnpackLog(event, "ReputationRecorded", log); err != nil {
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

func (_VaiJuntoReputation *VaiJuntoReputationFilterer) ParseReputationRecorded(log types.Log) (*VaiJuntoReputationReputationRecorded, error) {
	event := new(VaiJuntoReputationReputationRecorded)
	if err := _VaiJuntoReputation.contract.UnpackLog(event, "ReputationRecorded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
