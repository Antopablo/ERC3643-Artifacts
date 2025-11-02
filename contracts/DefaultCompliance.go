// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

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

// Reference imports to suppress errors if they are not otherwise used.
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

// DefaultComplianceMetaData contains all meta data concerning the DefaultCompliance contract.
var DefaultComplianceMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"AgentAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"AgentRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"TokenAgentAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"TokenAgentRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenUnbound\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"addAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"addTokenAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"bindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"canTransfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"created\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"destroyed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"isAgent\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"isTokenAgent\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"isTokenBound\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"removeAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"removeTokenAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenBound\",\"outputs\":[{\"internalType\":\"contractIToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"transferred\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"unbindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b5061001a3361001f565b61006f565b600080546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b610c618061007e6000396000f3fe608060405234801561001057600080fd5b506004361061011b5760003560e01c80638d2ea772116100b2578063993e8b9511610081578063e46638e611610066578063e46638e614610234578063f2fde38b1461024b578063ff3e69541461025e57600080fd5b8063993e8b951461020e578063cdde29321461022157600080fd5b80638d2ea772146101835780638da5cb5b146101c357806393e62f07146101e857806397a6278e146101fb57600080fd5b80635f8dead3116100ee5780635f8dead314610183578063715018a61461019557806384e798421461019d5780638baf29b4146101b057600080fd5b80631ffbb06414610120578063346531fa146101485780633ff5aa021461015b57806340db3b5014610170575b600080fd5b61013361012e366004610b81565b610271565b60405190151581526020015b60405180910390f35b610133610156366004610b81565b610284565b61016e610169366004610b81565b610346565b005b61016e61017e366004610b81565b61043d565b61016e610191366004610ba3565b5050565b61016e61056c565b61016e6101ab366004610b81565b610580565b61016e6101be366004610bcd565b505050565b6000546001600160a01b03165b6040516001600160a01b03909116815260200161013f565b6003546101d0906001600160a01b031681565b61016e610209366004610b81565b610620565b61013361021c366004610b81565b6106c0565b61016e61022f366004610b81565b6106e0565b610133610242366004610bcd565b60019392505050565b61016e610259366004610b81565b6107a1565b61016e61026c366004610b81565b610831565b600061027e6001836108f6565b92915050565b6001600160a01b03811660009081526002602052604081205460ff1615801561033157506003546040517f1ffbb0640000000000000000000000000000000000000000000000000000000081526001600160a01b03848116600483015290911690631ffbb06490602401602060405180830381865afa15801561030b573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061032f9190610c09565b155b1561033e57506000919050565b506001919050565b336103596000546001600160a01b031690565b6001600160a01b0316148061038a57506003546001600160a01b031615801561038a5750336001600160a01b038216145b6103db5760405162461bcd60e51b815260206004820152601c60248201527f6f6e6c79206f776e6572206f7220746f6b656e2063616e2063616c6c0000000060448201526064015b60405180910390fd5b6003805473ffffffffffffffffffffffffffffffffffffffff19166001600160a01b0383169081179091556040519081527f2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b906020015b60405180910390a150565b336104506000546001600160a01b031690565b6001600160a01b0316148061046d5750336001600160a01b038216145b6104b95760405162461bcd60e51b815260206004820152601c60248201527f6f6e6c79206f776e6572206f7220746f6b656e2063616e2063616c6c0000000060448201526064016103d2565b6003546001600160a01b038281169116146105165760405162461bcd60e51b815260206004820152601760248201527f5468697320746f6b656e206973206e6f7420626f756e6400000000000000000060448201526064016103d2565b6003805473ffffffffffffffffffffffffffffffffffffffff191690556040516001600160a01b03821681527f28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a90602001610432565b610574610994565b61057e60006109ee565b565b610588610994565b6001600160a01b0381166105de5760405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f20616464726573730060448201526064016103d2565b6105e9600182610a4b565b6040516001600160a01b038216907ff68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec590600090a250565b610628610994565b6001600160a01b03811661067e5760405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f20616464726573730060448201526064016103d2565b610689600182610ac7565b6040516001600160a01b038216907fed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b90600090a250565b6003546000906001600160a01b0383811691161461033e57506000919050565b6106e8610994565b6001600160a01b03811660009081526002602052604090205460ff166107505760405162461bcd60e51b815260206004820181905260248201527f54686973204167656e74206973206e6f7420726567697374657265642079657460448201526064016103d2565b6001600160a01b038116600081815260026020908152604091829020805460ff1916905590519182527f6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a69101610432565b6107a9610994565b6001600160a01b0381166108255760405162461bcd60e51b815260206004820152602660248201527f4f776e61626c653a206e6577206f776e657220697320746865207a65726f206160448201527f646472657373000000000000000000000000000000000000000000000000000060648201526084016103d2565b61082e816109ee565b50565b610839610994565b6001600160a01b03811660009081526002602052604090205460ff16156108a25760405162461bcd60e51b815260206004820181905260248201527f54686973204167656e7420697320616c7265616479207265676973746572656460448201526064016103d2565b6001600160a01b038116600081815260026020908152604091829020805460ff1916600117905590519182527fd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d9101610432565b60006001600160a01b0382166109745760405162461bcd60e51b815260206004820152602260248201527f526f6c65733a206163636f756e7420697320746865207a65726f20616464726560448201527f737300000000000000000000000000000000000000000000000000000000000060648201526084016103d2565b506001600160a01b03166000908152602091909152604090205460ff1690565b6000546001600160a01b0316331461057e5760405162461bcd60e51b815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e657260448201526064016103d2565b600080546001600160a01b0383811673ffffffffffffffffffffffffffffffffffffffff19831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b610a5582826108f6565b15610aa25760405162461bcd60e51b815260206004820152601f60248201527f526f6c65733a206163636f756e7420616c72656164792068617320726f6c650060448201526064016103d2565b6001600160a01b0316600090815260209190915260409020805460ff19166001179055565b610ad182826108f6565b610b435760405162461bcd60e51b815260206004820152602160248201527f526f6c65733a206163636f756e7420646f6573206e6f74206861766520726f6c60448201527f650000000000000000000000000000000000000000000000000000000000000060648201526084016103d2565b6001600160a01b0316600090815260209190915260409020805460ff19169055565b80356001600160a01b0381168114610b7c57600080fd5b919050565b600060208284031215610b9357600080fd5b610b9c82610b65565b9392505050565b60008060408385031215610bb657600080fd5b610bbf83610b65565b946020939093013593505050565b600080600060608486031215610be257600080fd5b610beb84610b65565b9250610bf960208501610b65565b9150604084013590509250925092565b600060208284031215610c1b57600080fd5b81518015158114610b9c57600080fdfea2646970667358221220815e4a245190df260c31ae3e27bb5435b2a3a5c9e9c48b50785f06ae257ac10964736f6c63430008110033",
}

// DefaultComplianceABI is the input ABI used to generate the binding from.
// Deprecated: Use DefaultComplianceMetaData.ABI instead.
var DefaultComplianceABI = DefaultComplianceMetaData.ABI

// DefaultComplianceBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use DefaultComplianceMetaData.Bin instead.
var DefaultComplianceBin = DefaultComplianceMetaData.Bin

// DeployDefaultCompliance deploys a new Ethereum contract, binding an instance of DefaultCompliance to it.
func DeployDefaultCompliance(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *DefaultCompliance, error) {
	parsed, err := DefaultComplianceMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(DefaultComplianceBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &DefaultCompliance{DefaultComplianceCaller: DefaultComplianceCaller{contract: contract}, DefaultComplianceTransactor: DefaultComplianceTransactor{contract: contract}, DefaultComplianceFilterer: DefaultComplianceFilterer{contract: contract}}, nil
}

// DefaultCompliance is an auto generated Go binding around an Ethereum contract.
type DefaultCompliance struct {
	DefaultComplianceCaller     // Read-only binding to the contract
	DefaultComplianceTransactor // Write-only binding to the contract
	DefaultComplianceFilterer   // Log filterer for contract events
}

// DefaultComplianceCaller is an auto generated read-only Go binding around an Ethereum contract.
type DefaultComplianceCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DefaultComplianceTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DefaultComplianceTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DefaultComplianceFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DefaultComplianceFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DefaultComplianceSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DefaultComplianceSession struct {
	Contract     *DefaultCompliance // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// DefaultComplianceCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DefaultComplianceCallerSession struct {
	Contract *DefaultComplianceCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// DefaultComplianceTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DefaultComplianceTransactorSession struct {
	Contract     *DefaultComplianceTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// DefaultComplianceRaw is an auto generated low-level Go binding around an Ethereum contract.
type DefaultComplianceRaw struct {
	Contract *DefaultCompliance // Generic contract binding to access the raw methods on
}

// DefaultComplianceCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DefaultComplianceCallerRaw struct {
	Contract *DefaultComplianceCaller // Generic read-only contract binding to access the raw methods on
}

// DefaultComplianceTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DefaultComplianceTransactorRaw struct {
	Contract *DefaultComplianceTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDefaultCompliance creates a new instance of DefaultCompliance, bound to a specific deployed contract.
func NewDefaultCompliance(address common.Address, backend bind.ContractBackend) (*DefaultCompliance, error) {
	contract, err := bindDefaultCompliance(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DefaultCompliance{DefaultComplianceCaller: DefaultComplianceCaller{contract: contract}, DefaultComplianceTransactor: DefaultComplianceTransactor{contract: contract}, DefaultComplianceFilterer: DefaultComplianceFilterer{contract: contract}}, nil
}

// NewDefaultComplianceCaller creates a new read-only instance of DefaultCompliance, bound to a specific deployed contract.
func NewDefaultComplianceCaller(address common.Address, caller bind.ContractCaller) (*DefaultComplianceCaller, error) {
	contract, err := bindDefaultCompliance(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceCaller{contract: contract}, nil
}

// NewDefaultComplianceTransactor creates a new write-only instance of DefaultCompliance, bound to a specific deployed contract.
func NewDefaultComplianceTransactor(address common.Address, transactor bind.ContractTransactor) (*DefaultComplianceTransactor, error) {
	contract, err := bindDefaultCompliance(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceTransactor{contract: contract}, nil
}

// NewDefaultComplianceFilterer creates a new log filterer instance of DefaultCompliance, bound to a specific deployed contract.
func NewDefaultComplianceFilterer(address common.Address, filterer bind.ContractFilterer) (*DefaultComplianceFilterer, error) {
	contract, err := bindDefaultCompliance(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceFilterer{contract: contract}, nil
}

// bindDefaultCompliance binds a generic wrapper to an already deployed contract.
func bindDefaultCompliance(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DefaultComplianceMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DefaultCompliance *DefaultComplianceRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DefaultCompliance.Contract.DefaultComplianceCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DefaultCompliance *DefaultComplianceRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.DefaultComplianceTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DefaultCompliance *DefaultComplianceRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.DefaultComplianceTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DefaultCompliance *DefaultComplianceCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DefaultCompliance.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DefaultCompliance *DefaultComplianceTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DefaultCompliance *DefaultComplianceTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.contract.Transact(opts, method, params...)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address , address , uint256 ) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCaller) CanTransfer(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int) (bool, error) {
	var out []interface{}
	err := _DefaultCompliance.contract.Call(opts, &out, "canTransfer", arg0, arg1, arg2)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address , address , uint256 ) view returns(bool)
func (_DefaultCompliance *DefaultComplianceSession) CanTransfer(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (bool, error) {
	return _DefaultCompliance.Contract.CanTransfer(&_DefaultCompliance.CallOpts, arg0, arg1, arg2)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address , address , uint256 ) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCallerSession) CanTransfer(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (bool, error) {
	return _DefaultCompliance.Contract.CanTransfer(&_DefaultCompliance.CallOpts, arg0, arg1, arg2)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCaller) IsAgent(opts *bind.CallOpts, _agent common.Address) (bool, error) {
	var out []interface{}
	err := _DefaultCompliance.contract.Call(opts, &out, "isAgent", _agent)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_DefaultCompliance *DefaultComplianceSession) IsAgent(_agent common.Address) (bool, error) {
	return _DefaultCompliance.Contract.IsAgent(&_DefaultCompliance.CallOpts, _agent)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCallerSession) IsAgent(_agent common.Address) (bool, error) {
	return _DefaultCompliance.Contract.IsAgent(&_DefaultCompliance.CallOpts, _agent)
}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCaller) IsTokenAgent(opts *bind.CallOpts, _agentAddress common.Address) (bool, error) {
	var out []interface{}
	err := _DefaultCompliance.contract.Call(opts, &out, "isTokenAgent", _agentAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_DefaultCompliance *DefaultComplianceSession) IsTokenAgent(_agentAddress common.Address) (bool, error) {
	return _DefaultCompliance.Contract.IsTokenAgent(&_DefaultCompliance.CallOpts, _agentAddress)
}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCallerSession) IsTokenAgent(_agentAddress common.Address) (bool, error) {
	return _DefaultCompliance.Contract.IsTokenAgent(&_DefaultCompliance.CallOpts, _agentAddress)
}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCaller) IsTokenBound(opts *bind.CallOpts, _token common.Address) (bool, error) {
	var out []interface{}
	err := _DefaultCompliance.contract.Call(opts, &out, "isTokenBound", _token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_DefaultCompliance *DefaultComplianceSession) IsTokenBound(_token common.Address) (bool, error) {
	return _DefaultCompliance.Contract.IsTokenBound(&_DefaultCompliance.CallOpts, _token)
}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_DefaultCompliance *DefaultComplianceCallerSession) IsTokenBound(_token common.Address) (bool, error) {
	return _DefaultCompliance.Contract.IsTokenBound(&_DefaultCompliance.CallOpts, _token)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_DefaultCompliance *DefaultComplianceCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DefaultCompliance.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_DefaultCompliance *DefaultComplianceSession) Owner() (common.Address, error) {
	return _DefaultCompliance.Contract.Owner(&_DefaultCompliance.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_DefaultCompliance *DefaultComplianceCallerSession) Owner() (common.Address, error) {
	return _DefaultCompliance.Contract.Owner(&_DefaultCompliance.CallOpts)
}

// TokenBound is a free data retrieval call binding the contract method 0x93e62f07.
//
// Solidity: function tokenBound() view returns(address)
func (_DefaultCompliance *DefaultComplianceCaller) TokenBound(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DefaultCompliance.contract.Call(opts, &out, "tokenBound")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenBound is a free data retrieval call binding the contract method 0x93e62f07.
//
// Solidity: function tokenBound() view returns(address)
func (_DefaultCompliance *DefaultComplianceSession) TokenBound() (common.Address, error) {
	return _DefaultCompliance.Contract.TokenBound(&_DefaultCompliance.CallOpts)
}

// TokenBound is a free data retrieval call binding the contract method 0x93e62f07.
//
// Solidity: function tokenBound() view returns(address)
func (_DefaultCompliance *DefaultComplianceCallerSession) TokenBound() (common.Address, error) {
	return _DefaultCompliance.Contract.TokenBound(&_DefaultCompliance.CallOpts)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) AddAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "addAgent", _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_DefaultCompliance *DefaultComplianceSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.AddAgent(&_DefaultCompliance.TransactOpts, _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.AddAgent(&_DefaultCompliance.TransactOpts, _agent)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) AddTokenAgent(opts *bind.TransactOpts, _agentAddress common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "addTokenAgent", _agentAddress)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_DefaultCompliance *DefaultComplianceSession) AddTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.AddTokenAgent(&_DefaultCompliance.TransactOpts, _agentAddress)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) AddTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.AddTokenAgent(&_DefaultCompliance.TransactOpts, _agentAddress)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) BindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "bindToken", _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_DefaultCompliance *DefaultComplianceSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.BindToken(&_DefaultCompliance.TransactOpts, _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.BindToken(&_DefaultCompliance.TransactOpts, _token)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) Created(opts *bind.TransactOpts, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "created", _to, _value)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceSession) Created(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.Created(&_DefaultCompliance.TransactOpts, _to, _value)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) Created(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.Created(&_DefaultCompliance.TransactOpts, _to, _value)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) Destroyed(opts *bind.TransactOpts, _from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "destroyed", _from, _value)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceSession) Destroyed(_from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.Destroyed(&_DefaultCompliance.TransactOpts, _from, _value)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) Destroyed(_from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.Destroyed(&_DefaultCompliance.TransactOpts, _from, _value)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) RemoveAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "removeAgent", _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_DefaultCompliance *DefaultComplianceSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.RemoveAgent(&_DefaultCompliance.TransactOpts, _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.RemoveAgent(&_DefaultCompliance.TransactOpts, _agent)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) RemoveTokenAgent(opts *bind.TransactOpts, _agentAddress common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "removeTokenAgent", _agentAddress)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_DefaultCompliance *DefaultComplianceSession) RemoveTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.RemoveTokenAgent(&_DefaultCompliance.TransactOpts, _agentAddress)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) RemoveTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.RemoveTokenAgent(&_DefaultCompliance.TransactOpts, _agentAddress)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_DefaultCompliance *DefaultComplianceTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_DefaultCompliance *DefaultComplianceSession) RenounceOwnership() (*types.Transaction, error) {
	return _DefaultCompliance.Contract.RenounceOwnership(&_DefaultCompliance.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _DefaultCompliance.Contract.RenounceOwnership(&_DefaultCompliance.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DefaultCompliance *DefaultComplianceSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.TransferOwnership(&_DefaultCompliance.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.TransferOwnership(&_DefaultCompliance.TransactOpts, newOwner)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) Transferred(opts *bind.TransactOpts, _from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "transferred", _from, _to, _value)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceSession) Transferred(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.Transferred(&_DefaultCompliance.TransactOpts, _from, _to, _value)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _value) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) Transferred(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.Transferred(&_DefaultCompliance.TransactOpts, _from, _to, _value)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_DefaultCompliance *DefaultComplianceTransactor) UnbindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.contract.Transact(opts, "unbindToken", _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_DefaultCompliance *DefaultComplianceSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.UnbindToken(&_DefaultCompliance.TransactOpts, _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_DefaultCompliance *DefaultComplianceTransactorSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _DefaultCompliance.Contract.UnbindToken(&_DefaultCompliance.TransactOpts, _token)
}

// DefaultComplianceAgentAddedIterator is returned from FilterAgentAdded and is used to iterate over the raw logs and unpacked data for AgentAdded events raised by the DefaultCompliance contract.
type DefaultComplianceAgentAddedIterator struct {
	Event *DefaultComplianceAgentAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DefaultComplianceAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DefaultComplianceAgentAdded)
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
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DefaultComplianceAgentAdded)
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

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DefaultComplianceAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DefaultComplianceAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DefaultComplianceAgentAdded represents a AgentAdded event raised by the DefaultCompliance contract.
type DefaultComplianceAgentAdded struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentAdded is a free log retrieval operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_DefaultCompliance *DefaultComplianceFilterer) FilterAgentAdded(opts *bind.FilterOpts, _agent []common.Address) (*DefaultComplianceAgentAddedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _DefaultCompliance.contract.FilterLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceAgentAddedIterator{contract: _DefaultCompliance.contract, event: "AgentAdded", logs: logs, sub: sub}, nil
}

// WatchAgentAdded is a free log subscription operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_DefaultCompliance *DefaultComplianceFilterer) WatchAgentAdded(opts *bind.WatchOpts, sink chan<- *DefaultComplianceAgentAdded, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _DefaultCompliance.contract.WatchLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DefaultComplianceAgentAdded)
				if err := _DefaultCompliance.contract.UnpackLog(event, "AgentAdded", log); err != nil {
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

// ParseAgentAdded is a log parse operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_DefaultCompliance *DefaultComplianceFilterer) ParseAgentAdded(log types.Log) (*DefaultComplianceAgentAdded, error) {
	event := new(DefaultComplianceAgentAdded)
	if err := _DefaultCompliance.contract.UnpackLog(event, "AgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DefaultComplianceAgentRemovedIterator is returned from FilterAgentRemoved and is used to iterate over the raw logs and unpacked data for AgentRemoved events raised by the DefaultCompliance contract.
type DefaultComplianceAgentRemovedIterator struct {
	Event *DefaultComplianceAgentRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DefaultComplianceAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DefaultComplianceAgentRemoved)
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
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DefaultComplianceAgentRemoved)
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

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DefaultComplianceAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DefaultComplianceAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DefaultComplianceAgentRemoved represents a AgentRemoved event raised by the DefaultCompliance contract.
type DefaultComplianceAgentRemoved struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentRemoved is a free log retrieval operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_DefaultCompliance *DefaultComplianceFilterer) FilterAgentRemoved(opts *bind.FilterOpts, _agent []common.Address) (*DefaultComplianceAgentRemovedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _DefaultCompliance.contract.FilterLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceAgentRemovedIterator{contract: _DefaultCompliance.contract, event: "AgentRemoved", logs: logs, sub: sub}, nil
}

// WatchAgentRemoved is a free log subscription operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_DefaultCompliance *DefaultComplianceFilterer) WatchAgentRemoved(opts *bind.WatchOpts, sink chan<- *DefaultComplianceAgentRemoved, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _DefaultCompliance.contract.WatchLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DefaultComplianceAgentRemoved)
				if err := _DefaultCompliance.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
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

// ParseAgentRemoved is a log parse operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_DefaultCompliance *DefaultComplianceFilterer) ParseAgentRemoved(log types.Log) (*DefaultComplianceAgentRemoved, error) {
	event := new(DefaultComplianceAgentRemoved)
	if err := _DefaultCompliance.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DefaultComplianceOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the DefaultCompliance contract.
type DefaultComplianceOwnershipTransferredIterator struct {
	Event *DefaultComplianceOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DefaultComplianceOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DefaultComplianceOwnershipTransferred)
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
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DefaultComplianceOwnershipTransferred)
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

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DefaultComplianceOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DefaultComplianceOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DefaultComplianceOwnershipTransferred represents a OwnershipTransferred event raised by the DefaultCompliance contract.
type DefaultComplianceOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DefaultCompliance *DefaultComplianceFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*DefaultComplianceOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DefaultCompliance.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceOwnershipTransferredIterator{contract: _DefaultCompliance.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DefaultCompliance *DefaultComplianceFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *DefaultComplianceOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DefaultCompliance.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DefaultComplianceOwnershipTransferred)
				if err := _DefaultCompliance.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DefaultCompliance *DefaultComplianceFilterer) ParseOwnershipTransferred(log types.Log) (*DefaultComplianceOwnershipTransferred, error) {
	event := new(DefaultComplianceOwnershipTransferred)
	if err := _DefaultCompliance.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DefaultComplianceTokenAgentAddedIterator is returned from FilterTokenAgentAdded and is used to iterate over the raw logs and unpacked data for TokenAgentAdded events raised by the DefaultCompliance contract.
type DefaultComplianceTokenAgentAddedIterator struct {
	Event *DefaultComplianceTokenAgentAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DefaultComplianceTokenAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DefaultComplianceTokenAgentAdded)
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
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DefaultComplianceTokenAgentAdded)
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

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DefaultComplianceTokenAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DefaultComplianceTokenAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DefaultComplianceTokenAgentAdded represents a TokenAgentAdded event raised by the DefaultCompliance contract.
type DefaultComplianceTokenAgentAdded struct {
	AgentAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTokenAgentAdded is a free log retrieval operation binding the contract event 0xd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d.
//
// Solidity: event TokenAgentAdded(address _agentAddress)
func (_DefaultCompliance *DefaultComplianceFilterer) FilterTokenAgentAdded(opts *bind.FilterOpts) (*DefaultComplianceTokenAgentAddedIterator, error) {

	logs, sub, err := _DefaultCompliance.contract.FilterLogs(opts, "TokenAgentAdded")
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceTokenAgentAddedIterator{contract: _DefaultCompliance.contract, event: "TokenAgentAdded", logs: logs, sub: sub}, nil
}

// WatchTokenAgentAdded is a free log subscription operation binding the contract event 0xd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d.
//
// Solidity: event TokenAgentAdded(address _agentAddress)
func (_DefaultCompliance *DefaultComplianceFilterer) WatchTokenAgentAdded(opts *bind.WatchOpts, sink chan<- *DefaultComplianceTokenAgentAdded) (event.Subscription, error) {

	logs, sub, err := _DefaultCompliance.contract.WatchLogs(opts, "TokenAgentAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DefaultComplianceTokenAgentAdded)
				if err := _DefaultCompliance.contract.UnpackLog(event, "TokenAgentAdded", log); err != nil {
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

// ParseTokenAgentAdded is a log parse operation binding the contract event 0xd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d.
//
// Solidity: event TokenAgentAdded(address _agentAddress)
func (_DefaultCompliance *DefaultComplianceFilterer) ParseTokenAgentAdded(log types.Log) (*DefaultComplianceTokenAgentAdded, error) {
	event := new(DefaultComplianceTokenAgentAdded)
	if err := _DefaultCompliance.contract.UnpackLog(event, "TokenAgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DefaultComplianceTokenAgentRemovedIterator is returned from FilterTokenAgentRemoved and is used to iterate over the raw logs and unpacked data for TokenAgentRemoved events raised by the DefaultCompliance contract.
type DefaultComplianceTokenAgentRemovedIterator struct {
	Event *DefaultComplianceTokenAgentRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DefaultComplianceTokenAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DefaultComplianceTokenAgentRemoved)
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
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DefaultComplianceTokenAgentRemoved)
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

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DefaultComplianceTokenAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DefaultComplianceTokenAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DefaultComplianceTokenAgentRemoved represents a TokenAgentRemoved event raised by the DefaultCompliance contract.
type DefaultComplianceTokenAgentRemoved struct {
	AgentAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTokenAgentRemoved is a free log retrieval operation binding the contract event 0x6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a6.
//
// Solidity: event TokenAgentRemoved(address _agentAddress)
func (_DefaultCompliance *DefaultComplianceFilterer) FilterTokenAgentRemoved(opts *bind.FilterOpts) (*DefaultComplianceTokenAgentRemovedIterator, error) {

	logs, sub, err := _DefaultCompliance.contract.FilterLogs(opts, "TokenAgentRemoved")
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceTokenAgentRemovedIterator{contract: _DefaultCompliance.contract, event: "TokenAgentRemoved", logs: logs, sub: sub}, nil
}

// WatchTokenAgentRemoved is a free log subscription operation binding the contract event 0x6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a6.
//
// Solidity: event TokenAgentRemoved(address _agentAddress)
func (_DefaultCompliance *DefaultComplianceFilterer) WatchTokenAgentRemoved(opts *bind.WatchOpts, sink chan<- *DefaultComplianceTokenAgentRemoved) (event.Subscription, error) {

	logs, sub, err := _DefaultCompliance.contract.WatchLogs(opts, "TokenAgentRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DefaultComplianceTokenAgentRemoved)
				if err := _DefaultCompliance.contract.UnpackLog(event, "TokenAgentRemoved", log); err != nil {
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

// ParseTokenAgentRemoved is a log parse operation binding the contract event 0x6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a6.
//
// Solidity: event TokenAgentRemoved(address _agentAddress)
func (_DefaultCompliance *DefaultComplianceFilterer) ParseTokenAgentRemoved(log types.Log) (*DefaultComplianceTokenAgentRemoved, error) {
	event := new(DefaultComplianceTokenAgentRemoved)
	if err := _DefaultCompliance.contract.UnpackLog(event, "TokenAgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DefaultComplianceTokenBoundIterator is returned from FilterTokenBound and is used to iterate over the raw logs and unpacked data for TokenBound events raised by the DefaultCompliance contract.
type DefaultComplianceTokenBoundIterator struct {
	Event *DefaultComplianceTokenBound // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DefaultComplianceTokenBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DefaultComplianceTokenBound)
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
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DefaultComplianceTokenBound)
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

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DefaultComplianceTokenBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DefaultComplianceTokenBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DefaultComplianceTokenBound represents a TokenBound event raised by the DefaultCompliance contract.
type DefaultComplianceTokenBound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenBound is a free log retrieval operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_DefaultCompliance *DefaultComplianceFilterer) FilterTokenBound(opts *bind.FilterOpts) (*DefaultComplianceTokenBoundIterator, error) {

	logs, sub, err := _DefaultCompliance.contract.FilterLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceTokenBoundIterator{contract: _DefaultCompliance.contract, event: "TokenBound", logs: logs, sub: sub}, nil
}

// WatchTokenBound is a free log subscription operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_DefaultCompliance *DefaultComplianceFilterer) WatchTokenBound(opts *bind.WatchOpts, sink chan<- *DefaultComplianceTokenBound) (event.Subscription, error) {

	logs, sub, err := _DefaultCompliance.contract.WatchLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DefaultComplianceTokenBound)
				if err := _DefaultCompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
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

// ParseTokenBound is a log parse operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_DefaultCompliance *DefaultComplianceFilterer) ParseTokenBound(log types.Log) (*DefaultComplianceTokenBound, error) {
	event := new(DefaultComplianceTokenBound)
	if err := _DefaultCompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DefaultComplianceTokenUnboundIterator is returned from FilterTokenUnbound and is used to iterate over the raw logs and unpacked data for TokenUnbound events raised by the DefaultCompliance contract.
type DefaultComplianceTokenUnboundIterator struct {
	Event *DefaultComplianceTokenUnbound // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DefaultComplianceTokenUnboundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DefaultComplianceTokenUnbound)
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
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DefaultComplianceTokenUnbound)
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

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DefaultComplianceTokenUnboundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DefaultComplianceTokenUnboundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DefaultComplianceTokenUnbound represents a TokenUnbound event raised by the DefaultCompliance contract.
type DefaultComplianceTokenUnbound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenUnbound is a free log retrieval operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_DefaultCompliance *DefaultComplianceFilterer) FilterTokenUnbound(opts *bind.FilterOpts) (*DefaultComplianceTokenUnboundIterator, error) {

	logs, sub, err := _DefaultCompliance.contract.FilterLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return &DefaultComplianceTokenUnboundIterator{contract: _DefaultCompliance.contract, event: "TokenUnbound", logs: logs, sub: sub}, nil
}

// WatchTokenUnbound is a free log subscription operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_DefaultCompliance *DefaultComplianceFilterer) WatchTokenUnbound(opts *bind.WatchOpts, sink chan<- *DefaultComplianceTokenUnbound) (event.Subscription, error) {

	logs, sub, err := _DefaultCompliance.contract.WatchLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DefaultComplianceTokenUnbound)
				if err := _DefaultCompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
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

// ParseTokenUnbound is a log parse operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_DefaultCompliance *DefaultComplianceFilterer) ParseTokenUnbound(log types.Log) (*DefaultComplianceTokenUnbound, error) {
	event := new(DefaultComplianceTokenUnbound)
	if err := _DefaultCompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
