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

// AgentRoleUpgradeableMetaData contains all meta data concerning the AgentRoleUpgradeable contract.
var AgentRoleUpgradeableMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"AgentAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"AgentRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"addAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"isAgent\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"removeAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b506105db806100206000396000f3fe608060405234801561001057600080fd5b50600436106100725760003560e01c80638da5cb5b116100505780638da5cb5b146100bc57806397a6278e146100d7578063f2fde38b146100ea57600080fd5b80631ffbb06414610077578063715018a61461009f57806384e79842146100a9575b600080fd5b61008a610085366004610575565b6100fd565b60405190151581526020015b60405180910390f35b6100a7610110565b005b6100a76100b7366004610575565b610124565b6033546040516001600160a01b039091168152602001610096565b6100a76100e5366004610575565b6101c9565b6100a76100f8366004610575565b610269565b600061010a6065836102f9565b92915050565b610118610397565b61012260006103f1565b565b61012c610397565b6001600160a01b0381166101875760405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f20616464726573730060448201526064015b60405180910390fd5b61019260658261045b565b6040516001600160a01b038216907ff68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec590600090a250565b6101d1610397565b6001600160a01b0381166102275760405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f206164647265737300604482015260640161017e565b6102326065826104d7565b6040516001600160a01b038216907fed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b90600090a250565b610271610397565b6001600160a01b0381166102ed5760405162461bcd60e51b815260206004820152602660248201527f4f776e61626c653a206e6577206f776e657220697320746865207a65726f206160448201527f6464726573730000000000000000000000000000000000000000000000000000606482015260840161017e565b6102f6816103f1565b50565b60006001600160a01b0382166103775760405162461bcd60e51b815260206004820152602260248201527f526f6c65733a206163636f756e7420697320746865207a65726f20616464726560448201527f7373000000000000000000000000000000000000000000000000000000000000606482015260840161017e565b506001600160a01b03166000908152602091909152604090205460ff1690565b6033546001600160a01b031633146101225760405162461bcd60e51b815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572604482015260640161017e565b603380546001600160a01b038381167fffffffffffffffffffffffff0000000000000000000000000000000000000000831681179093556040519116919082907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e090600090a35050565b61046582826102f9565b156104b25760405162461bcd60e51b815260206004820152601f60248201527f526f6c65733a206163636f756e7420616c72656164792068617320726f6c6500604482015260640161017e565b6001600160a01b0316600090815260209190915260409020805460ff19166001179055565b6104e182826102f9565b6105535760405162461bcd60e51b815260206004820152602160248201527f526f6c65733a206163636f756e7420646f6573206e6f74206861766520726f6c60448201527f6500000000000000000000000000000000000000000000000000000000000000606482015260840161017e565b6001600160a01b0316600090815260209190915260409020805460ff19169055565b60006020828403121561058757600080fd5b81356001600160a01b038116811461059e57600080fd5b939250505056fea264697066735822122004bb1772a175cb65afd09f2aaf70e7373b44b47513ef66b2beb9368b1ef551b764736f6c63430008110033",
}

// AgentRoleUpgradeableABI is the input ABI used to generate the binding from.
// Deprecated: Use AgentRoleUpgradeableMetaData.ABI instead.
var AgentRoleUpgradeableABI = AgentRoleUpgradeableMetaData.ABI

// AgentRoleUpgradeableBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AgentRoleUpgradeableMetaData.Bin instead.
var AgentRoleUpgradeableBin = AgentRoleUpgradeableMetaData.Bin

// DeployAgentRoleUpgradeable deploys a new Ethereum contract, binding an instance of AgentRoleUpgradeable to it.
func DeployAgentRoleUpgradeable(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *AgentRoleUpgradeable, error) {
	parsed, err := AgentRoleUpgradeableMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AgentRoleUpgradeableBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &AgentRoleUpgradeable{AgentRoleUpgradeableCaller: AgentRoleUpgradeableCaller{contract: contract}, AgentRoleUpgradeableTransactor: AgentRoleUpgradeableTransactor{contract: contract}, AgentRoleUpgradeableFilterer: AgentRoleUpgradeableFilterer{contract: contract}}, nil
}

// AgentRoleUpgradeable is an auto generated Go binding around an Ethereum contract.
type AgentRoleUpgradeable struct {
	AgentRoleUpgradeableCaller     // Read-only binding to the contract
	AgentRoleUpgradeableTransactor // Write-only binding to the contract
	AgentRoleUpgradeableFilterer   // Log filterer for contract events
}

// AgentRoleUpgradeableCaller is an auto generated read-only Go binding around an Ethereum contract.
type AgentRoleUpgradeableCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AgentRoleUpgradeableTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AgentRoleUpgradeableTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AgentRoleUpgradeableFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AgentRoleUpgradeableFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AgentRoleUpgradeableSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AgentRoleUpgradeableSession struct {
	Contract     *AgentRoleUpgradeable // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// AgentRoleUpgradeableCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AgentRoleUpgradeableCallerSession struct {
	Contract *AgentRoleUpgradeableCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// AgentRoleUpgradeableTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AgentRoleUpgradeableTransactorSession struct {
	Contract     *AgentRoleUpgradeableTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// AgentRoleUpgradeableRaw is an auto generated low-level Go binding around an Ethereum contract.
type AgentRoleUpgradeableRaw struct {
	Contract *AgentRoleUpgradeable // Generic contract binding to access the raw methods on
}

// AgentRoleUpgradeableCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AgentRoleUpgradeableCallerRaw struct {
	Contract *AgentRoleUpgradeableCaller // Generic read-only contract binding to access the raw methods on
}

// AgentRoleUpgradeableTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AgentRoleUpgradeableTransactorRaw struct {
	Contract *AgentRoleUpgradeableTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAgentRoleUpgradeable creates a new instance of AgentRoleUpgradeable, bound to a specific deployed contract.
func NewAgentRoleUpgradeable(address common.Address, backend bind.ContractBackend) (*AgentRoleUpgradeable, error) {
	contract, err := bindAgentRoleUpgradeable(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeable{AgentRoleUpgradeableCaller: AgentRoleUpgradeableCaller{contract: contract}, AgentRoleUpgradeableTransactor: AgentRoleUpgradeableTransactor{contract: contract}, AgentRoleUpgradeableFilterer: AgentRoleUpgradeableFilterer{contract: contract}}, nil
}

// NewAgentRoleUpgradeableCaller creates a new read-only instance of AgentRoleUpgradeable, bound to a specific deployed contract.
func NewAgentRoleUpgradeableCaller(address common.Address, caller bind.ContractCaller) (*AgentRoleUpgradeableCaller, error) {
	contract, err := bindAgentRoleUpgradeable(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeableCaller{contract: contract}, nil
}

// NewAgentRoleUpgradeableTransactor creates a new write-only instance of AgentRoleUpgradeable, bound to a specific deployed contract.
func NewAgentRoleUpgradeableTransactor(address common.Address, transactor bind.ContractTransactor) (*AgentRoleUpgradeableTransactor, error) {
	contract, err := bindAgentRoleUpgradeable(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeableTransactor{contract: contract}, nil
}

// NewAgentRoleUpgradeableFilterer creates a new log filterer instance of AgentRoleUpgradeable, bound to a specific deployed contract.
func NewAgentRoleUpgradeableFilterer(address common.Address, filterer bind.ContractFilterer) (*AgentRoleUpgradeableFilterer, error) {
	contract, err := bindAgentRoleUpgradeable(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeableFilterer{contract: contract}, nil
}

// bindAgentRoleUpgradeable binds a generic wrapper to an already deployed contract.
func bindAgentRoleUpgradeable(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AgentRoleUpgradeableMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AgentRoleUpgradeable *AgentRoleUpgradeableRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AgentRoleUpgradeable.Contract.AgentRoleUpgradeableCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AgentRoleUpgradeable *AgentRoleUpgradeableRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.AgentRoleUpgradeableTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AgentRoleUpgradeable *AgentRoleUpgradeableRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.AgentRoleUpgradeableTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AgentRoleUpgradeable *AgentRoleUpgradeableCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AgentRoleUpgradeable.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.contract.Transact(opts, method, params...)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableCaller) IsAgent(opts *bind.CallOpts, _agent common.Address) (bool, error) {
	var out []interface{}
	err := _AgentRoleUpgradeable.contract.Call(opts, &out, "isAgent", _agent)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableSession) IsAgent(_agent common.Address) (bool, error) {
	return _AgentRoleUpgradeable.Contract.IsAgent(&_AgentRoleUpgradeable.CallOpts, _agent)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableCallerSession) IsAgent(_agent common.Address) (bool, error) {
	return _AgentRoleUpgradeable.Contract.IsAgent(&_AgentRoleUpgradeable.CallOpts, _agent)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AgentRoleUpgradeable.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableSession) Owner() (common.Address, error) {
	return _AgentRoleUpgradeable.Contract.Owner(&_AgentRoleUpgradeable.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableCallerSession) Owner() (common.Address, error) {
	return _AgentRoleUpgradeable.Contract.Owner(&_AgentRoleUpgradeable.CallOpts)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactor) AddAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.contract.Transact(opts, "addAgent", _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.AddAgent(&_AgentRoleUpgradeable.TransactOpts, _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactorSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.AddAgent(&_AgentRoleUpgradeable.TransactOpts, _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactor) RemoveAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.contract.Transact(opts, "removeAgent", _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.RemoveAgent(&_AgentRoleUpgradeable.TransactOpts, _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactorSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.RemoveAgent(&_AgentRoleUpgradeable.TransactOpts, _agent)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableSession) RenounceOwnership() (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.RenounceOwnership(&_AgentRoleUpgradeable.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.RenounceOwnership(&_AgentRoleUpgradeable.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.TransferOwnership(&_AgentRoleUpgradeable.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AgentRoleUpgradeable *AgentRoleUpgradeableTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AgentRoleUpgradeable.Contract.TransferOwnership(&_AgentRoleUpgradeable.TransactOpts, newOwner)
}

// AgentRoleUpgradeableAgentAddedIterator is returned from FilterAgentAdded and is used to iterate over the raw logs and unpacked data for AgentAdded events raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableAgentAddedIterator struct {
	Event *AgentRoleUpgradeableAgentAdded // Event containing the contract specifics and raw log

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
func (it *AgentRoleUpgradeableAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AgentRoleUpgradeableAgentAdded)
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
		it.Event = new(AgentRoleUpgradeableAgentAdded)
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
func (it *AgentRoleUpgradeableAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AgentRoleUpgradeableAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AgentRoleUpgradeableAgentAdded represents a AgentAdded event raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableAgentAdded struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentAdded is a free log retrieval operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) FilterAgentAdded(opts *bind.FilterOpts, _agent []common.Address) (*AgentRoleUpgradeableAgentAddedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _AgentRoleUpgradeable.contract.FilterLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeableAgentAddedIterator{contract: _AgentRoleUpgradeable.contract, event: "AgentAdded", logs: logs, sub: sub}, nil
}

// WatchAgentAdded is a free log subscription operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) WatchAgentAdded(opts *bind.WatchOpts, sink chan<- *AgentRoleUpgradeableAgentAdded, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _AgentRoleUpgradeable.contract.WatchLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AgentRoleUpgradeableAgentAdded)
				if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "AgentAdded", log); err != nil {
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
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) ParseAgentAdded(log types.Log) (*AgentRoleUpgradeableAgentAdded, error) {
	event := new(AgentRoleUpgradeableAgentAdded)
	if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "AgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AgentRoleUpgradeableAgentRemovedIterator is returned from FilterAgentRemoved and is used to iterate over the raw logs and unpacked data for AgentRemoved events raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableAgentRemovedIterator struct {
	Event *AgentRoleUpgradeableAgentRemoved // Event containing the contract specifics and raw log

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
func (it *AgentRoleUpgradeableAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AgentRoleUpgradeableAgentRemoved)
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
		it.Event = new(AgentRoleUpgradeableAgentRemoved)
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
func (it *AgentRoleUpgradeableAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AgentRoleUpgradeableAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AgentRoleUpgradeableAgentRemoved represents a AgentRemoved event raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableAgentRemoved struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentRemoved is a free log retrieval operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) FilterAgentRemoved(opts *bind.FilterOpts, _agent []common.Address) (*AgentRoleUpgradeableAgentRemovedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _AgentRoleUpgradeable.contract.FilterLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeableAgentRemovedIterator{contract: _AgentRoleUpgradeable.contract, event: "AgentRemoved", logs: logs, sub: sub}, nil
}

// WatchAgentRemoved is a free log subscription operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) WatchAgentRemoved(opts *bind.WatchOpts, sink chan<- *AgentRoleUpgradeableAgentRemoved, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _AgentRoleUpgradeable.contract.WatchLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AgentRoleUpgradeableAgentRemoved)
				if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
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
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) ParseAgentRemoved(log types.Log) (*AgentRoleUpgradeableAgentRemoved, error) {
	event := new(AgentRoleUpgradeableAgentRemoved)
	if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AgentRoleUpgradeableInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableInitializedIterator struct {
	Event *AgentRoleUpgradeableInitialized // Event containing the contract specifics and raw log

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
func (it *AgentRoleUpgradeableInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AgentRoleUpgradeableInitialized)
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
		it.Event = new(AgentRoleUpgradeableInitialized)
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
func (it *AgentRoleUpgradeableInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AgentRoleUpgradeableInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AgentRoleUpgradeableInitialized represents a Initialized event raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) FilterInitialized(opts *bind.FilterOpts) (*AgentRoleUpgradeableInitializedIterator, error) {

	logs, sub, err := _AgentRoleUpgradeable.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeableInitializedIterator{contract: _AgentRoleUpgradeable.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AgentRoleUpgradeableInitialized) (event.Subscription, error) {

	logs, sub, err := _AgentRoleUpgradeable.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AgentRoleUpgradeableInitialized)
				if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) ParseInitialized(log types.Log) (*AgentRoleUpgradeableInitialized, error) {
	event := new(AgentRoleUpgradeableInitialized)
	if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AgentRoleUpgradeableOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableOwnershipTransferredIterator struct {
	Event *AgentRoleUpgradeableOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *AgentRoleUpgradeableOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AgentRoleUpgradeableOwnershipTransferred)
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
		it.Event = new(AgentRoleUpgradeableOwnershipTransferred)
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
func (it *AgentRoleUpgradeableOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AgentRoleUpgradeableOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AgentRoleUpgradeableOwnershipTransferred represents a OwnershipTransferred event raised by the AgentRoleUpgradeable contract.
type AgentRoleUpgradeableOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*AgentRoleUpgradeableOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AgentRoleUpgradeable.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &AgentRoleUpgradeableOwnershipTransferredIterator{contract: _AgentRoleUpgradeable.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *AgentRoleUpgradeableOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AgentRoleUpgradeable.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AgentRoleUpgradeableOwnershipTransferred)
				if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_AgentRoleUpgradeable *AgentRoleUpgradeableFilterer) ParseOwnershipTransferred(log types.Log) (*AgentRoleUpgradeableOwnershipTransferred, error) {
	event := new(AgentRoleUpgradeableOwnershipTransferred)
	if err := _AgentRoleUpgradeable.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
