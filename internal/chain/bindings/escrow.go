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

type VaiJuntoEscrowItinerary struct {
	Id                [32]byte
	Passenger         common.Address
	TotalAmount       *big.Int
	EarliestDeparture *big.Int
	CompletedSegments *big.Int
	SegmentCount      *big.Int
	Status            uint8
	CreatedAt         *big.Int
}

type VaiJuntoEscrowSegmentInput struct {
	SegmentId   [32]byte
	Driver      common.Address
	Company     common.Address
	PriceCents  *big.Int
	DepartureAt *big.Int
}

type VaiJuntoEscrowSegmentState struct {
	SegmentId   [32]byte
	Driver      common.Address
	Company     common.Address
	PriceCents  *big.Int
	DepartureAt *big.Int
	Status      uint8
	CompletedAt *big.Int
}

var VaiJuntoEscrowMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_reputation\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cancelByDriver\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cancelByPassenger\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"completeSegment\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"createItinerary\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segments\",\"type\":\"tuple[]\",\"internalType\":\"structVaiJuntoEscrow.SegmentInput[]\",\"components\":[{\"name\":\"segmentId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"driver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"company\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"priceCents\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"departureAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getItinerary\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structVaiJuntoEscrow.Itinerary\",\"components\":[{\"name\":\"id\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"passenger\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"totalAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"earliestDeparture\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"completedSegments\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"segmentCount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"status\",\"type\":\"uint8\",\"internalType\":\"enumVaiJuntoEscrow.ItineraryStatus\"},{\"name\":\"createdAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getSegment\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structVaiJuntoEscrow.SegmentState\",\"components\":[{\"name\":\"segmentId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"driver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"company\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"priceCents\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"departureAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"status\",\"type\":\"uint8\",\"internalType\":\"enumVaiJuntoEscrow.SegmentStatus\"},{\"name\":\"completedAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getSegmentParticipation\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"passenger\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"driver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"itineraryStatus\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"segmentStatus\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getSegments\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple[]\",\"internalType\":\"structVaiJuntoEscrow.SegmentState[]\",\"components\":[{\"name\":\"segmentId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"driver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"company\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"priceCents\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"departureAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"status\",\"type\":\"uint8\",\"internalType\":\"enumVaiJuntoEscrow.SegmentStatus\"},{\"name\":\"completedAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"reportNoShow\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"reason\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"reputation\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIVaiJuntoReputationSystem\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"token\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIVaiJuntoToken\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"ItineraryCancelledByDriver\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"driver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"refundedAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ItineraryCancelledByPassenger\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"passenger\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"refundedAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"retainedAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ItineraryCreated\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"passenger\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"totalAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"segmentCount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ItinerarySettled\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"totalAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"NoShowReported\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"driver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"passenger\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"driverPaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"passengerRefunded\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SegmentCompleted\",\"inputs\":[{\"name\":\"itineraryId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"segmentIndex\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"driver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"completedAt\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
	Bin: "0x60c06040523480156200001157600080fd5b50604051620025d0380380620025d08339810160408190526200003491620000d0565b6001600160a01b038216158015906200005557506001600160a01b03811615155b6200009b5760405162461bcd60e51b8152602060048201526012602482015271496e76616c696420646570656e64656e637960701b604482015260640160405180910390fd5b6001600160a01b039182166080521660a05262000108565b80516001600160a01b0381168114620000cb57600080fd5b919050565b60008060408385031215620000e457600080fd5b620000ef83620000b3565b9150620000ff60208401620000b3565b90509250929050565b60805160a05161244e62000182600039600081816101440152818161091d0152818161104a0152611b03015260008181610203015281816107f901528181610b2701528181610c2b01528181610d8601528181610e63015281816115a00152818161188401528181611a180152611d25015261244e6000f3fe608060405234801561001057600080fd5b50600436106100a95760003560e01c8063c52164c611610071578063c52164c61461013f578063cd74847d1461017e578063d81f395814610191578063fa9af520146101a4578063fb461b2f146101b7578063fc0c546a146101fe57600080fd5b80633f51f3de146100ae578063708943bc146100d7578063a1173371146100f7578063a710803114610117578063c1eb1eb21461012c575b600080fd5b6100c16100bc366004611f3b565b610225565b6040516100ce9190611f6a565b60405180910390f35b6100ea6100e5366004611fdb565b6102d2565b6040516100ce919061205c565b61010a610105366004611f3b565b6103da565b6040516100ce919061206a565b61012a610125366004611fdb565b6104ce565b005b61012a61013a366004611fdb565b6106a1565b6101667f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020016100ce565b61012a61018c366004611f3b565b6109cf565b61012a61019f3660046120b8565b6110fe565b61012a6101b2366004612137565b61169f565b6101ca6101c5366004611fdb565b611c20565b604080516001600160a01b03958616815294909316602085015260ff918216928401929092521660608201526080016100ce565b6101667f000000000000000000000000000000000000000000000000000000000000000081565b61022d611ec0565b600082815260208181526040918290208251610100810184528154815260018201546001600160a01b031692810192909252600281015492820192909252600382015460608201526004820154608082015260058083015460a0830152600683015491929160c084019160ff909116908111156102ac576102ac611f54565b60058111156102bd576102bd611f54565b81526020016007820154815250509050919050565b6102da611f06565b60008381526020819052604090206005015482106103135760405162461bcd60e51b815260040161030a906121b7565b60405180910390fd5b6000838152600160205260409020805483908110610333576103336121e6565b60009182526020918290206040805160e08101825260079093029091018054835260018101546001600160a01b039081169484019490945260028082015490941691830191909152600381015460608301526004810154608083015260058101549192909160a084019160ff909116908111156103b2576103b2611f54565b60028111156103c3576103c3611f54565b815260200160068201548152505090505b92915050565b606060016000838152602001908152602001600020805480602002602001604051908101604052809291908181526020016000905b828210156104c35760008481526020908190206040805160e081018252600786029092018054835260018101546001600160a01b039081169484019490945260028082015490941691830191909152600381015460608301526004810154608083015260058101549192909160a084019160ff9091169081111561049557610495611f54565b60028111156104a6576104a6611f54565b81526020016006820154815250508152602001906001019061040f565b505050509050919050565b60008281526020819052604090206001600682015460ff1660058111156104f7576104f7611f54565b146105145760405162461bcd60e51b815260040161030a906121fc565b806005015482106105375760405162461bcd60e51b815260040161030a906121b7565b6000838152600160205260408120805484908110610557576105576121e6565b6000918252602090912060079091020160018101549091506001600160a01b031633146105965760405162461bcd60e51b815260040161030a9061222a565b6000600582015460ff1660028111156105b1576105b1611f54565b146105fa5760405162461bcd60e51b815260206004820152601960248201527814d959db595b9d08185b1c9958591e48199a5b985b1a5e9959603a1b604482015260640161030a565b60058101805460ff1916600190811790915542600683015560048301805460009061062690849061226d565b909155505060018101546040514281526001600160a01b0390911690849086907f3c3dac146bb8b2729920adc890a469edeb59ada61ef87c3f69990c2082e383fb9060200160405180910390a4816005015482600401540361069b5760068201805460ff1916600217905561069b8483611d0a565b50505050565b60008281526020819052604090206001600682015460ff1660058111156106ca576106ca611f54565b146106e75760405162461bcd60e51b815260040161030a906121fc565b6004810154156107355760405162461bcd60e51b815260206004820152601960248201527814d959db595b9d08185b1c9958591e4818dbdb5c1b195d1959603a1b604482015260640161030a565b806005015482106107585760405162461bcd60e51b815260040161030a906121b7565b6000838152600160205260408120805484908110610778576107786121e6565b6000918252602090912060079091020160018101549091506001600160a01b031633146107b75760405162461bcd60e51b815260040161030a9061222a565b60068201805460ff191660049081179091556001830154600284015460405163a9059cbb60e01b81526001600160a01b039283169381019390935260248301527f0000000000000000000000000000000000000000000000000000000000000000169063a9059cbb906044016020604051808303816000875af1158015610842573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906108669190612280565b6108825760405162461bcd60e51b815260040161030a906122a9565b600181015460405163caa406d160e01b815260048101869052602481018590526001600160a01b039182166044820181905260648201526005608482015260c060a4820152603f60c48201527f4d6f746f72697374612063616e63656c6f75206361726f6e6120717565206a6160e48201527f20706f7373756961207061737361676569726f20636f6e6669726d61646f2e006101048201527f00000000000000000000000000000000000000000000000000000000000000009091169063caa406d19061012401600060405180830381600087803b15801561096457600080fd5b505af1158015610978573d6000803e3d6000fd5b50505050600181015460028301546040519081526001600160a01b0390911690849086907fd72fbb5ff8160b12af773d801f89a8ac854204f6c96a81a3a41ad3d427430dcc9060200160405180910390a450505050565b60008181526020819052604090206001600682015460ff1660058111156109f8576109f8611f54565b14610a155760405162461bcd60e51b815260040161030a906121fc565b60018101546001600160a01b03163314610a625760405162461bcd60e51b815260206004820152600e60248201526d27b7363c903830b9b9b2b733b2b960911b604482015260640161030a565b600481015415610ab05760405162461bcd60e51b815260206004820152601960248201527814d959db595b9d08185b1c9958591e4818dbdb5c1b195d1959603a1b604482015260640161030a565b60068101805460ff191660039081179091558101546000904210610ad5576000610ae5565b428260030154610ae591906122d0565b9050600080620151808310610bb5576002840154600185015460405163a9059cbb60e01b81526001600160a01b039182166004820152602481018390529193507f0000000000000000000000000000000000000000000000000000000000000000169063a9059cbb906044016020604051808303816000875af1158015610b70573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610b949190612280565b610bb05760405162461bcd60e51b815260040161030a906122a9565b6110ab565b611c208310610e17576000858152600160205260408120905b8154811015610d425760006064838381548110610bed57610bed6121e6565b906000526020600020906007020160030154601e610c0b91906122e3565b610c1591906122fa565b90508015610d2f57610c27818561226d565b93507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb848481548110610c6a57610c6a6121e6565b600091825260209091206007909102016001015460405160e083901b6001600160e01b03191681526001600160a01b039091166004820152602481018490526044016020604051808303816000875af1158015610ccb573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610cef9190612280565b610d2f5760405162461bcd60e51b8152602060048201526011602482015270111c9a5d995c881999594819985a5b1959607a1b604482015260640161030a565b5080610d3a8161231c565b915050610bce565b50818560020154610d5391906122d0565b92508215610e1157600185015460405163a9059cbb60e01b81526001600160a01b039182166004820152602481018590527f00000000000000000000000000000000000000000000000000000000000000009091169063a9059cbb906044016020604051808303816000875af1158015610dd1573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610df59190612280565b610e115760405162461bcd60e51b815260040161030a906122a9565b506110ab565b6000858152600160205260408120905b8154811015610fae57818181548110610e4257610e426121e6565b90600052602060002090600702016003015483610e5f919061226d565b92507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb838381548110610ea257610ea26121e6565b906000526020600020906007020160010160009054906101000a90046001600160a01b0316848481548110610ed957610ed96121e6565b60009182526020909120600360079092020101546040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044016020604051808303816000875af1158015610f38573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610f5c9190612280565b610f9c5760405162461bcd60e51b8152602060048201526011602482015270111c9a5d995c881999594819985a5b1959607a1b604482015260640161030a565b80610fa68161231c565b915050610e27565b50600185015460405163caa406d160e01b815260048101889052600060248201526001600160a01b039182166044820181905260648201526003608482015260c060a4820152603d60c48201527f43616e63656c616d656e746f2074617264696f20656665747561646f20636f6d60e48201527f206d656e6f73206465203220686f72617320646120706172746964612e0000006101048201527f00000000000000000000000000000000000000000000000000000000000000009091169063caa406d19061012401600060405180830381600087803b15801561109157600080fd5b505af11580156110a5573d6000803e3d6000fd5b50505050505b600184015460408051848152602081018490526001600160a01b039092169187917f5815b1f2558a1e25223ef4e79929e6586aff9123ae6f334cf2e1af71922a9fba910160405180910390a35050505050565b826111415760405162461bcd60e51b8152602060048201526013602482015272125b9d985b1a59081a5d1a5b995c985c9e5259606a1b604482015260640161030a565b60008381526020819052604081206006015460ff16600581111561116757611167611f54565b146111b45760405162461bcd60e51b815260206004820152601860248201527f4974696e657261727920616c7265616479206578697374730000000000000000604482015260640161030a565b806111ef5760405162461bcd60e51b815260206004820152600b60248201526a4e6f207365676d656e747360a81b604482015260640161030a565b600083815260016020526040812060001990825b848110156114a2573686868381811061121e5761121e6121e6565b60a00291909101915050803561126a5760405162461bcd60e51b8152602060048201526011602482015270125b9d985b1a59081cd959db595b9d1259607a1b604482015260640161030a565b600061127c6040830160208401612335565b6001600160a01b0316036112c35760405162461bcd60e51b815260206004820152600e60248201526d24b73b30b634b210323934bb32b960911b604482015260640161030a565b60008160600135116113075760405162461bcd60e51b815260206004820152600d60248201526c496e76616c696420707269636560981b604482015260640161030a565b600081608001351161134f5760405162461bcd60e51b8152602060048201526011602482015270496e76616c69642064657061727475726560781b604482015260640161030a565b61135d60608201358661226d565b9450838160800135101561137357806080013593505b826040518060e001604052808360000135815260200183602001602081019061139c9190612335565b6001600160a01b031681526020016113ba6060850160408601612335565b6001600160a01b031681526060808501356020830152608085013560408301520160008152600060209182018190528354600180820186559482529082902083516007909202019081559082015181840180546001600160a01b03199081166001600160a01b039384161790915560408401516002808501805490931691909316179055606083015160038301556080830151600483015560a0830151600583018054949593949193909260ff1990921691849081111561147d5761147d611f54565b021790555060c08201518160060155505050808061149a9061231c565b915050611203565b506040805161010081018252878152336020820152908101849052606081018390526000608082015260a0810185905260c08101600181524260209182015260008881528082526040908190208351815591830151600180840180546001600160a01b0319166001600160a01b0390931692909217909155908301516002830155606083015160038301556080830151600483015560a083015160058084019190915560c08401516006840180549193909260ff1990921691849081111561156c5761156c611f54565b021790555060e091909101516007909101556040516323b872dd60e01b8152336004820152306024820152604481018490527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906323b872dd906064016020604051808303816000875af11580156115f1573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906116159190612280565b61165a5760405162461bcd60e51b8152602060048201526016602482015275115cd8dc9bddc81d1c985b9cd9995c8819985a5b195960521b604482015260640161030a565b6040805184815260208101869052339188917f585dafa34abf68710b66d8a2fa1d599d597212618ae2d0a142c97f88814eb548910160405180910390a3505050505050565b60008481526020819052604090206001600682015460ff1660058111156116c8576116c8611f54565b146116e55760405162461bcd60e51b815260040161030a906121fc565b806005015484106117085760405162461bcd60e51b815260040161030a906121b7565b6000858152600160205260408120805486908110611728576117286121e6565b6000918252602090912060079091020160018101549091506001600160a01b031633146117675760405162461bcd60e51b815260040161030a9061222a565b6000600582015460ff16600281111561178257611782611f54565b146117cb5760405162461bcd60e51b815260206004820152601960248201527814d959db595b9d08185b1c9958591e48199a5b985b1a5e9959603a1b604482015260640161030a565b6005818101805460ff1990811660021790915560068401805490911690911790556000868152600160205260408120815b81548110156119d2576001828281548110611819576118196121e6565b600091825260209091206005600790920201015460ff16600281111561184157611841611f54565b148061184c57508781145b156119c057818181548110611863576118636121e6565b90600052602060002090600702016003015483611880919061226d565b92507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb8383815481106118c3576118c36121e6565b906000526020600020906007020160010160009054906101000a90046001600160a01b03168484815481106118fa576118fa6121e6565b60009182526020909120600360079092020101546040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044016020604051808303816000875af1158015611959573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061197d9190612280565b6119c05760405162461bcd60e51b8152602060048201526014602482015273111c9a5d995c881c185e5bdd5d0819985a5b195960621b604482015260640161030a565b806119ca8161231c565b9150506117fc565b5060008285600201546119e591906122d0565b90508015611aa357600185015460405163a9059cbb60e01b81526001600160a01b039182166004820152602481018390527f00000000000000000000000000000000000000000000000000000000000000009091169063a9059cbb906044016020604051808303816000875af1158015611a63573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611a879190612280565b611aa35760405162461bcd60e51b815260040161030a906122a9565b600086611ac8576040518060600160405280603981526020016123e060399139611aff565b87878080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152505050505b90507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663caa406d18b8b8860010160009054906101000a90046001600160a01b03168a60010160009054906101000a90046001600160a01b03166002876040518763ffffffff1660e01b8152600401611b869695949392919061235e565b600060405180830381600087803b158015611ba057600080fd5b505af1158015611bb4573d6000803e3d6000fd5b5050505060018581015490870154604080516001600160a01b039283168152602081018890529081018590529116908a908c907fac25fe424f9124113e112c43fbb14aebec321d39ef2c6847c801f015321cd8859060600160405180910390a450505050505050505050565b600082815260208190526040812081908190819081600682015460ff166005811115611c4e57611c4e611f54565b1480611c5e575080600501548610155b15611c7757600080600080945094509450945050611d01565b6000878152600160205260408120805488908110611c9757611c976121e6565b6000918252602090912060018085015460079093029091019081015460068501549193506001600160a01b0392831692169060ff166005811115611cdd57611cdd611f54565b600584015460ff166002811115611cf657611cf6611f54565b955095509550955050505b92959194509250565b6000828152600160205260408120905b8154811015611e7c577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb838381548110611d6457611d646121e6565b906000526020600020906007020160010160009054906101000a90046001600160a01b0316848481548110611d9b57611d9b6121e6565b60009182526020909120600360079092020101546040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044016020604051808303816000875af1158015611dfa573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611e1e9190612280565b611e6a5760405162461bcd60e51b815260206004820152601a60248201527f536574746c656d656e74207472616e73666572206661696c6564000000000000604482015260640161030a565b80611e748161231c565b915050611d1a565b50827fa5a2325fdb6546524917cd60f7ff0f338ad2d36c8faa1f9d4ea64d85bff7f9b08360020154604051611eb391815260200190565b60405180910390a2505050565b6040805161010081018252600080825260208201819052918101829052606081018290526080810182905260a081018290529060c08201905b8152602001600081525090565b6040805160e08101825260008082526020820181905291810182905260608101829052608081018290529060a0820190611ef9565b600060208284031215611f4d57600080fd5b5035919050565b634e487b7160e01b600052602160045260246000fd5b815181526020808301516001600160a01b03169082015260408083015190820152606080830151908201526080808301519082015260a0808301519082015260c082015161010082019060068110611fc457611fc4611f54565b8060c08401525060e083015160e083015292915050565b60008060408385031215611fee57600080fd5b50508035926020909101359150565b80518252602081015160018060a01b0380821660208501528060408401511660408501525050606081015160608301526080810151608083015260a08101516003811061204c5761204c611f54565b60a083015260c090810151910152565b60e081016103d48284611ffd565b6020808252825182820181905260009190848201906040850190845b818110156120ac57612099838551611ffd565b9284019260e09290920191600101612086565b50909695505050505050565b6000806000604084860312156120cd57600080fd5b83359250602084013567ffffffffffffffff808211156120ec57600080fd5b818601915086601f83011261210057600080fd5b81358181111561210f57600080fd5b87602060a08302850101111561212457600080fd5b6020830194508093505050509250925092565b6000806000806060858703121561214d57600080fd5b8435935060208501359250604085013567ffffffffffffffff8082111561217357600080fd5b818701915087601f83011261218757600080fd5b81358181111561219657600080fd5b8860208285010111156121a857600080fd5b95989497505060200194505050565b602080825260159082015274092dcecc2d8d2c840e6cacedacadce840d2dcc8caf605b1b604082015260600190565b634e487b7160e01b600052603260045260246000fd5b6020808252601490820152734974696e6572617279206e6f742061637469766560601b604082015260600190565b60208082526013908201527227b7363c9039b2b3b6b2b73a10323934bb32b960691b604082015260600190565b634e487b7160e01b600052601160045260246000fd5b808201808211156103d4576103d4612257565b60006020828403121561229257600080fd5b815180151581146122a257600080fd5b9392505050565b6020808252600d908201526c1499599d5b990819985a5b1959609a1b604082015260600190565b818103818111156103d4576103d4612257565b80820281158282048414176103d4576103d4612257565b60008261231757634e487b7160e01b600052601260045260246000fd5b500490565b60006001820161232e5761232e612257565b5060010190565b60006020828403121561234757600080fd5b81356001600160a01b03811681146122a257600080fd5b86815260006020878184015260018060a01b03808816604085015280871660608501525060ff8516608084015260c060a084015283518060c085015260005b818110156123b95785810183015185820160e00152820161239d565b50600060e0828601015260e0601f19601f8301168501019250505097965050505050505056fe5061737361676569726f206e616f20636f6d7061726563657520616f206c6f63616c20646520656d62617271756520284e6f2d73686f77292ea2646970667358221220413d6b036753712ae68dafbccb87d65e37e2e79ab6236b28bc1c0e6d6a056b8664736f6c63430008140033",
}

var VaiJuntoEscrowABI = VaiJuntoEscrowMetaData.ABI

var VaiJuntoEscrowBin = VaiJuntoEscrowMetaData.Bin

func DeployVaiJuntoEscrow(auth *bind.TransactOpts, backend bind.ContractBackend, _token common.Address, _reputation common.Address) (common.Address, *types.Transaction, *VaiJuntoEscrow, error) {
	parsed, err := VaiJuntoEscrowMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VaiJuntoEscrowBin), backend, _token, _reputation)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VaiJuntoEscrow{VaiJuntoEscrowCaller: VaiJuntoEscrowCaller{contract: contract}, VaiJuntoEscrowTransactor: VaiJuntoEscrowTransactor{contract: contract}, VaiJuntoEscrowFilterer: VaiJuntoEscrowFilterer{contract: contract}}, nil
}

type VaiJuntoEscrow struct {
	VaiJuntoEscrowCaller
	VaiJuntoEscrowTransactor
	VaiJuntoEscrowFilterer
}

type VaiJuntoEscrowCaller struct {
	contract *bind.BoundContract
}

type VaiJuntoEscrowTransactor struct {
	contract *bind.BoundContract
}

type VaiJuntoEscrowFilterer struct {
	contract *bind.BoundContract
}

type VaiJuntoEscrowSession struct {
	Contract     *VaiJuntoEscrow
	CallOpts     bind.CallOpts
	TransactOpts bind.TransactOpts
}

type VaiJuntoEscrowCallerSession struct {
	Contract *VaiJuntoEscrowCaller
	CallOpts bind.CallOpts
}

type VaiJuntoEscrowTransactorSession struct {
	Contract     *VaiJuntoEscrowTransactor
	TransactOpts bind.TransactOpts
}

type VaiJuntoEscrowRaw struct {
	Contract *VaiJuntoEscrow
}

type VaiJuntoEscrowCallerRaw struct {
	Contract *VaiJuntoEscrowCaller
}

type VaiJuntoEscrowTransactorRaw struct {
	Contract *VaiJuntoEscrowTransactor
}

func NewVaiJuntoEscrow(address common.Address, backend bind.ContractBackend) (*VaiJuntoEscrow, error) {
	contract, err := bindVaiJuntoEscrow(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrow{VaiJuntoEscrowCaller: VaiJuntoEscrowCaller{contract: contract}, VaiJuntoEscrowTransactor: VaiJuntoEscrowTransactor{contract: contract}, VaiJuntoEscrowFilterer: VaiJuntoEscrowFilterer{contract: contract}}, nil
}

func NewVaiJuntoEscrowCaller(address common.Address, caller bind.ContractCaller) (*VaiJuntoEscrowCaller, error) {
	contract, err := bindVaiJuntoEscrow(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowCaller{contract: contract}, nil
}

func NewVaiJuntoEscrowTransactor(address common.Address, transactor bind.ContractTransactor) (*VaiJuntoEscrowTransactor, error) {
	contract, err := bindVaiJuntoEscrow(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowTransactor{contract: contract}, nil
}

func NewVaiJuntoEscrowFilterer(address common.Address, filterer bind.ContractFilterer) (*VaiJuntoEscrowFilterer, error) {
	contract, err := bindVaiJuntoEscrow(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowFilterer{contract: contract}, nil
}

func bindVaiJuntoEscrow(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VaiJuntoEscrowMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

func (_VaiJuntoEscrow *VaiJuntoEscrowRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoEscrow.Contract.VaiJuntoEscrowCaller.contract.Call(opts, result, method, params...)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.VaiJuntoEscrowTransactor.contract.Transfer(opts)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.VaiJuntoEscrowTransactor.contract.Transact(opts, method, params...)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoEscrow.Contract.contract.Call(opts, result, method, params...)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.contract.Transfer(opts)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.contract.Transact(opts, method, params...)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) GetItinerary(opts *bind.CallOpts, itineraryId [32]byte) (VaiJuntoEscrowItinerary, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "getItinerary", itineraryId)

	if err != nil {
		return *new(VaiJuntoEscrowItinerary), err
	}

	out0 := *abi.ConvertType(out[0], new(VaiJuntoEscrowItinerary)).(*VaiJuntoEscrowItinerary)

	return out0, err

}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) GetItinerary(itineraryId [32]byte) (VaiJuntoEscrowItinerary, error) {
	return _VaiJuntoEscrow.Contract.GetItinerary(&_VaiJuntoEscrow.CallOpts, itineraryId)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) GetItinerary(itineraryId [32]byte) (VaiJuntoEscrowItinerary, error) {
	return _VaiJuntoEscrow.Contract.GetItinerary(&_VaiJuntoEscrow.CallOpts, itineraryId)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) GetSegment(opts *bind.CallOpts, itineraryId [32]byte, segmentIndex *big.Int) (VaiJuntoEscrowSegmentState, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "getSegment", itineraryId, segmentIndex)

	if err != nil {
		return *new(VaiJuntoEscrowSegmentState), err
	}

	out0 := *abi.ConvertType(out[0], new(VaiJuntoEscrowSegmentState)).(*VaiJuntoEscrowSegmentState)

	return out0, err

}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) GetSegment(itineraryId [32]byte, segmentIndex *big.Int) (VaiJuntoEscrowSegmentState, error) {
	return _VaiJuntoEscrow.Contract.GetSegment(&_VaiJuntoEscrow.CallOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) GetSegment(itineraryId [32]byte, segmentIndex *big.Int) (VaiJuntoEscrowSegmentState, error) {
	return _VaiJuntoEscrow.Contract.GetSegment(&_VaiJuntoEscrow.CallOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) GetSegmentParticipation(opts *bind.CallOpts, itineraryId [32]byte, segmentIndex *big.Int) (struct {
	Passenger       common.Address
	Driver          common.Address
	ItineraryStatus uint8
	SegmentStatus   uint8
}, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "getSegmentParticipation", itineraryId, segmentIndex)

	outstruct := new(struct {
		Passenger       common.Address
		Driver          common.Address
		ItineraryStatus uint8
		SegmentStatus   uint8
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Passenger = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Driver = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.ItineraryStatus = *abi.ConvertType(out[2], new(uint8)).(*uint8)
	outstruct.SegmentStatus = *abi.ConvertType(out[3], new(uint8)).(*uint8)

	return *outstruct, err

}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) GetSegmentParticipation(itineraryId [32]byte, segmentIndex *big.Int) (struct {
	Passenger       common.Address
	Driver          common.Address
	ItineraryStatus uint8
	SegmentStatus   uint8
}, error) {
	return _VaiJuntoEscrow.Contract.GetSegmentParticipation(&_VaiJuntoEscrow.CallOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) GetSegmentParticipation(itineraryId [32]byte, segmentIndex *big.Int) (struct {
	Passenger       common.Address
	Driver          common.Address
	ItineraryStatus uint8
	SegmentStatus   uint8
}, error) {
	return _VaiJuntoEscrow.Contract.GetSegmentParticipation(&_VaiJuntoEscrow.CallOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) GetSegments(opts *bind.CallOpts, itineraryId [32]byte) ([]VaiJuntoEscrowSegmentState, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "getSegments", itineraryId)

	if err != nil {
		return *new([]VaiJuntoEscrowSegmentState), err
	}

	out0 := *abi.ConvertType(out[0], new([]VaiJuntoEscrowSegmentState)).(*[]VaiJuntoEscrowSegmentState)

	return out0, err

}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) GetSegments(itineraryId [32]byte) ([]VaiJuntoEscrowSegmentState, error) {
	return _VaiJuntoEscrow.Contract.GetSegments(&_VaiJuntoEscrow.CallOpts, itineraryId)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) GetSegments(itineraryId [32]byte) ([]VaiJuntoEscrowSegmentState, error) {
	return _VaiJuntoEscrow.Contract.GetSegments(&_VaiJuntoEscrow.CallOpts, itineraryId)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) Reputation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "reputation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) Reputation() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Reputation(&_VaiJuntoEscrow.CallOpts)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) Reputation() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Reputation(&_VaiJuntoEscrow.CallOpts)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) Token() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Token(&_VaiJuntoEscrow.CallOpts)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) Token() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Token(&_VaiJuntoEscrow.CallOpts)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) CancelByDriver(opts *bind.TransactOpts, itineraryId [32]byte, segmentIndex *big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "cancelByDriver", itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) CancelByDriver(itineraryId [32]byte, segmentIndex *big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelByDriver(&_VaiJuntoEscrow.TransactOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) CancelByDriver(itineraryId [32]byte, segmentIndex *big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelByDriver(&_VaiJuntoEscrow.TransactOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) CancelByPassenger(opts *bind.TransactOpts, itineraryId [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "cancelByPassenger", itineraryId)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) CancelByPassenger(itineraryId [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelByPassenger(&_VaiJuntoEscrow.TransactOpts, itineraryId)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) CancelByPassenger(itineraryId [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelByPassenger(&_VaiJuntoEscrow.TransactOpts, itineraryId)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) CompleteSegment(opts *bind.TransactOpts, itineraryId [32]byte, segmentIndex *big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "completeSegment", itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) CompleteSegment(itineraryId [32]byte, segmentIndex *big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CompleteSegment(&_VaiJuntoEscrow.TransactOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) CompleteSegment(itineraryId [32]byte, segmentIndex *big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CompleteSegment(&_VaiJuntoEscrow.TransactOpts, itineraryId, segmentIndex)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) CreateItinerary(opts *bind.TransactOpts, itineraryId [32]byte, segments []VaiJuntoEscrowSegmentInput) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "createItinerary", itineraryId, segments)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) CreateItinerary(itineraryId [32]byte, segments []VaiJuntoEscrowSegmentInput) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CreateItinerary(&_VaiJuntoEscrow.TransactOpts, itineraryId, segments)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) CreateItinerary(itineraryId [32]byte, segments []VaiJuntoEscrowSegmentInput) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CreateItinerary(&_VaiJuntoEscrow.TransactOpts, itineraryId, segments)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) ReportNoShow(opts *bind.TransactOpts, itineraryId [32]byte, segmentIndex *big.Int, reason string) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "reportNoShow", itineraryId, segmentIndex, reason)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowSession) ReportNoShow(itineraryId [32]byte, segmentIndex *big.Int, reason string) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.ReportNoShow(&_VaiJuntoEscrow.TransactOpts, itineraryId, segmentIndex, reason)
}

func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) ReportNoShow(itineraryId [32]byte, segmentIndex *big.Int, reason string) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.ReportNoShow(&_VaiJuntoEscrow.TransactOpts, itineraryId, segmentIndex, reason)
}

type VaiJuntoEscrowItineraryCancelledByDriverIterator struct {
	Event *VaiJuntoEscrowItineraryCancelledByDriver

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoEscrowItineraryCancelledByDriverIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowItineraryCancelledByDriver)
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
		it.Event = new(VaiJuntoEscrowItineraryCancelledByDriver)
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

func (it *VaiJuntoEscrowItineraryCancelledByDriverIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoEscrowItineraryCancelledByDriverIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoEscrowItineraryCancelledByDriver struct {
	ItineraryId    [32]byte
	SegmentIndex   *big.Int
	Driver         common.Address
	RefundedAmount *big.Int
	Raw            types.Log
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterItineraryCancelledByDriver(opts *bind.FilterOpts, itineraryId [][32]byte, segmentIndex []*big.Int, driver []common.Address) (*VaiJuntoEscrowItineraryCancelledByDriverIterator, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var segmentIndexRule []interface{}
	for _, segmentIndexItem := range segmentIndex {
		segmentIndexRule = append(segmentIndexRule, segmentIndexItem)
	}
	var driverRule []interface{}
	for _, driverItem := range driver {
		driverRule = append(driverRule, driverItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "ItineraryCancelledByDriver", itineraryIdRule, segmentIndexRule, driverRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowItineraryCancelledByDriverIterator{contract: _VaiJuntoEscrow.contract, event: "ItineraryCancelledByDriver", logs: logs, sub: sub}, nil
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchItineraryCancelledByDriver(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowItineraryCancelledByDriver, itineraryId [][32]byte, segmentIndex []*big.Int, driver []common.Address) (event.Subscription, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var segmentIndexRule []interface{}
	for _, segmentIndexItem := range segmentIndex {
		segmentIndexRule = append(segmentIndexRule, segmentIndexItem)
	}
	var driverRule []interface{}
	for _, driverItem := range driver {
		driverRule = append(driverRule, driverItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "ItineraryCancelledByDriver", itineraryIdRule, segmentIndexRule, driverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoEscrowItineraryCancelledByDriver)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItineraryCancelledByDriver", log); err != nil {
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

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseItineraryCancelledByDriver(log types.Log) (*VaiJuntoEscrowItineraryCancelledByDriver, error) {
	event := new(VaiJuntoEscrowItineraryCancelledByDriver)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItineraryCancelledByDriver", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoEscrowItineraryCancelledByPassengerIterator struct {
	Event *VaiJuntoEscrowItineraryCancelledByPassenger

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoEscrowItineraryCancelledByPassengerIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowItineraryCancelledByPassenger)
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
		it.Event = new(VaiJuntoEscrowItineraryCancelledByPassenger)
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

func (it *VaiJuntoEscrowItineraryCancelledByPassengerIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoEscrowItineraryCancelledByPassengerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoEscrowItineraryCancelledByPassenger struct {
	ItineraryId    [32]byte
	Passenger      common.Address
	RefundedAmount *big.Int
	RetainedAmount *big.Int
	Raw            types.Log
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterItineraryCancelledByPassenger(opts *bind.FilterOpts, itineraryId [][32]byte, passenger []common.Address) (*VaiJuntoEscrowItineraryCancelledByPassengerIterator, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var passengerRule []interface{}
	for _, passengerItem := range passenger {
		passengerRule = append(passengerRule, passengerItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "ItineraryCancelledByPassenger", itineraryIdRule, passengerRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowItineraryCancelledByPassengerIterator{contract: _VaiJuntoEscrow.contract, event: "ItineraryCancelledByPassenger", logs: logs, sub: sub}, nil
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchItineraryCancelledByPassenger(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowItineraryCancelledByPassenger, itineraryId [][32]byte, passenger []common.Address) (event.Subscription, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var passengerRule []interface{}
	for _, passengerItem := range passenger {
		passengerRule = append(passengerRule, passengerItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "ItineraryCancelledByPassenger", itineraryIdRule, passengerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoEscrowItineraryCancelledByPassenger)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItineraryCancelledByPassenger", log); err != nil {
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

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseItineraryCancelledByPassenger(log types.Log) (*VaiJuntoEscrowItineraryCancelledByPassenger, error) {
	event := new(VaiJuntoEscrowItineraryCancelledByPassenger)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItineraryCancelledByPassenger", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoEscrowItineraryCreatedIterator struct {
	Event *VaiJuntoEscrowItineraryCreated

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoEscrowItineraryCreatedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowItineraryCreated)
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
		it.Event = new(VaiJuntoEscrowItineraryCreated)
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

func (it *VaiJuntoEscrowItineraryCreatedIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoEscrowItineraryCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoEscrowItineraryCreated struct {
	ItineraryId  [32]byte
	Passenger    common.Address
	TotalAmount  *big.Int
	SegmentCount *big.Int
	Raw          types.Log
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterItineraryCreated(opts *bind.FilterOpts, itineraryId [][32]byte, passenger []common.Address) (*VaiJuntoEscrowItineraryCreatedIterator, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var passengerRule []interface{}
	for _, passengerItem := range passenger {
		passengerRule = append(passengerRule, passengerItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "ItineraryCreated", itineraryIdRule, passengerRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowItineraryCreatedIterator{contract: _VaiJuntoEscrow.contract, event: "ItineraryCreated", logs: logs, sub: sub}, nil
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchItineraryCreated(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowItineraryCreated, itineraryId [][32]byte, passenger []common.Address) (event.Subscription, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var passengerRule []interface{}
	for _, passengerItem := range passenger {
		passengerRule = append(passengerRule, passengerItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "ItineraryCreated", itineraryIdRule, passengerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoEscrowItineraryCreated)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItineraryCreated", log); err != nil {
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

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseItineraryCreated(log types.Log) (*VaiJuntoEscrowItineraryCreated, error) {
	event := new(VaiJuntoEscrowItineraryCreated)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItineraryCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoEscrowItinerarySettledIterator struct {
	Event *VaiJuntoEscrowItinerarySettled

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoEscrowItinerarySettledIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowItinerarySettled)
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
		it.Event = new(VaiJuntoEscrowItinerarySettled)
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

func (it *VaiJuntoEscrowItinerarySettledIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoEscrowItinerarySettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoEscrowItinerarySettled struct {
	ItineraryId [32]byte
	TotalAmount *big.Int
	Raw         types.Log
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterItinerarySettled(opts *bind.FilterOpts, itineraryId [][32]byte) (*VaiJuntoEscrowItinerarySettledIterator, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "ItinerarySettled", itineraryIdRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowItinerarySettledIterator{contract: _VaiJuntoEscrow.contract, event: "ItinerarySettled", logs: logs, sub: sub}, nil
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchItinerarySettled(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowItinerarySettled, itineraryId [][32]byte) (event.Subscription, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "ItinerarySettled", itineraryIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoEscrowItinerarySettled)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItinerarySettled", log); err != nil {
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

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseItinerarySettled(log types.Log) (*VaiJuntoEscrowItinerarySettled, error) {
	event := new(VaiJuntoEscrowItinerarySettled)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ItinerarySettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoEscrowNoShowReportedIterator struct {
	Event *VaiJuntoEscrowNoShowReported

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoEscrowNoShowReportedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowNoShowReported)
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
		it.Event = new(VaiJuntoEscrowNoShowReported)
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

func (it *VaiJuntoEscrowNoShowReportedIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoEscrowNoShowReportedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoEscrowNoShowReported struct {
	ItineraryId       [32]byte
	SegmentIndex      *big.Int
	Driver            common.Address
	Passenger         common.Address
	DriverPaid        *big.Int
	PassengerRefunded *big.Int
	Raw               types.Log
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterNoShowReported(opts *bind.FilterOpts, itineraryId [][32]byte, segmentIndex []*big.Int, driver []common.Address) (*VaiJuntoEscrowNoShowReportedIterator, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var segmentIndexRule []interface{}
	for _, segmentIndexItem := range segmentIndex {
		segmentIndexRule = append(segmentIndexRule, segmentIndexItem)
	}
	var driverRule []interface{}
	for _, driverItem := range driver {
		driverRule = append(driverRule, driverItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "NoShowReported", itineraryIdRule, segmentIndexRule, driverRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowNoShowReportedIterator{contract: _VaiJuntoEscrow.contract, event: "NoShowReported", logs: logs, sub: sub}, nil
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchNoShowReported(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowNoShowReported, itineraryId [][32]byte, segmentIndex []*big.Int, driver []common.Address) (event.Subscription, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var segmentIndexRule []interface{}
	for _, segmentIndexItem := range segmentIndex {
		segmentIndexRule = append(segmentIndexRule, segmentIndexItem)
	}
	var driverRule []interface{}
	for _, driverItem := range driver {
		driverRule = append(driverRule, driverItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "NoShowReported", itineraryIdRule, segmentIndexRule, driverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoEscrowNoShowReported)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "NoShowReported", log); err != nil {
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

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseNoShowReported(log types.Log) (*VaiJuntoEscrowNoShowReported, error) {
	event := new(VaiJuntoEscrowNoShowReported)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "NoShowReported", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

type VaiJuntoEscrowSegmentCompletedIterator struct {
	Event *VaiJuntoEscrowSegmentCompleted

	contract *bind.BoundContract
	event    string

	logs chan types.Log
	sub  ethereum.Subscription
	done bool
	fail error
}

func (it *VaiJuntoEscrowSegmentCompletedIterator) Next() bool {

	if it.fail != nil {
		return false
	}

	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowSegmentCompleted)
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
		it.Event = new(VaiJuntoEscrowSegmentCompleted)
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

func (it *VaiJuntoEscrowSegmentCompletedIterator) Error() error {
	return it.fail
}

func (it *VaiJuntoEscrowSegmentCompletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

type VaiJuntoEscrowSegmentCompleted struct {
	ItineraryId  [32]byte
	SegmentIndex *big.Int
	Driver       common.Address
	CompletedAt  *big.Int
	Raw          types.Log
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterSegmentCompleted(opts *bind.FilterOpts, itineraryId [][32]byte, segmentIndex []*big.Int, driver []common.Address) (*VaiJuntoEscrowSegmentCompletedIterator, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var segmentIndexRule []interface{}
	for _, segmentIndexItem := range segmentIndex {
		segmentIndexRule = append(segmentIndexRule, segmentIndexItem)
	}
	var driverRule []interface{}
	for _, driverItem := range driver {
		driverRule = append(driverRule, driverItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "SegmentCompleted", itineraryIdRule, segmentIndexRule, driverRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowSegmentCompletedIterator{contract: _VaiJuntoEscrow.contract, event: "SegmentCompleted", logs: logs, sub: sub}, nil
}

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchSegmentCompleted(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowSegmentCompleted, itineraryId [][32]byte, segmentIndex []*big.Int, driver []common.Address) (event.Subscription, error) {

	var itineraryIdRule []interface{}
	for _, itineraryIdItem := range itineraryId {
		itineraryIdRule = append(itineraryIdRule, itineraryIdItem)
	}
	var segmentIndexRule []interface{}
	for _, segmentIndexItem := range segmentIndex {
		segmentIndexRule = append(segmentIndexRule, segmentIndexItem)
	}
	var driverRule []interface{}
	for _, driverItem := range driver {
		driverRule = append(driverRule, driverItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "SegmentCompleted", itineraryIdRule, segmentIndexRule, driverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:

				event := new(VaiJuntoEscrowSegmentCompleted)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "SegmentCompleted", log); err != nil {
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

func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseSegmentCompleted(log types.Log) (*VaiJuntoEscrowSegmentCompleted, error) {
	event := new(VaiJuntoEscrowSegmentCompleted)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "SegmentCompleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
