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

// IComplianceMetaData contains all meta data concerning the ICompliance contract.
var IComplianceMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"TokenAgentAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"TokenAgentRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenUnbound\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"addTokenAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"bindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"canTransfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"created\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"destroyed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"isTokenAgent\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"isTokenBound\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"removeTokenAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferred\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"unbindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IComplianceABI is the input ABI used to generate the binding from.
// Deprecated: Use IComplianceMetaData.ABI instead.
var IComplianceABI = IComplianceMetaData.ABI

// ICompliance is an auto generated Go binding around an Ethereum contract.
type ICompliance struct {
	IComplianceCaller     // Read-only binding to the contract
	IComplianceTransactor // Write-only binding to the contract
	IComplianceFilterer   // Log filterer for contract events
}

// IComplianceCaller is an auto generated read-only Go binding around an Ethereum contract.
type IComplianceCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IComplianceTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IComplianceTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IComplianceFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IComplianceFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IComplianceSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IComplianceSession struct {
	Contract     *ICompliance      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IComplianceCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IComplianceCallerSession struct {
	Contract *IComplianceCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// IComplianceTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IComplianceTransactorSession struct {
	Contract     *IComplianceTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// IComplianceRaw is an auto generated low-level Go binding around an Ethereum contract.
type IComplianceRaw struct {
	Contract *ICompliance // Generic contract binding to access the raw methods on
}

// IComplianceCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IComplianceCallerRaw struct {
	Contract *IComplianceCaller // Generic read-only contract binding to access the raw methods on
}

// IComplianceTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IComplianceTransactorRaw struct {
	Contract *IComplianceTransactor // Generic write-only contract binding to access the raw methods on
}

// NewICompliance creates a new instance of ICompliance, bound to a specific deployed contract.
func NewICompliance(address common.Address, backend bind.ContractBackend) (*ICompliance, error) {
	contract, err := bindICompliance(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ICompliance{IComplianceCaller: IComplianceCaller{contract: contract}, IComplianceTransactor: IComplianceTransactor{contract: contract}, IComplianceFilterer: IComplianceFilterer{contract: contract}}, nil
}

// NewIComplianceCaller creates a new read-only instance of ICompliance, bound to a specific deployed contract.
func NewIComplianceCaller(address common.Address, caller bind.ContractCaller) (*IComplianceCaller, error) {
	contract, err := bindICompliance(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IComplianceCaller{contract: contract}, nil
}

// NewIComplianceTransactor creates a new write-only instance of ICompliance, bound to a specific deployed contract.
func NewIComplianceTransactor(address common.Address, transactor bind.ContractTransactor) (*IComplianceTransactor, error) {
	contract, err := bindICompliance(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IComplianceTransactor{contract: contract}, nil
}

// NewIComplianceFilterer creates a new log filterer instance of ICompliance, bound to a specific deployed contract.
func NewIComplianceFilterer(address common.Address, filterer bind.ContractFilterer) (*IComplianceFilterer, error) {
	contract, err := bindICompliance(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IComplianceFilterer{contract: contract}, nil
}

// bindICompliance binds a generic wrapper to an already deployed contract.
func bindICompliance(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IComplianceMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ICompliance *IComplianceRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ICompliance.Contract.IComplianceCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ICompliance *IComplianceRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ICompliance.Contract.IComplianceTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ICompliance *IComplianceRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ICompliance.Contract.IComplianceTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ICompliance *IComplianceCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ICompliance.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ICompliance *IComplianceTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ICompliance.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ICompliance *IComplianceTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ICompliance.Contract.contract.Transact(opts, method, params...)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_ICompliance *IComplianceCaller) CanTransfer(opts *bind.CallOpts, _from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	var out []interface{}
	err := _ICompliance.contract.Call(opts, &out, "canTransfer", _from, _to, _amount)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_ICompliance *IComplianceSession) CanTransfer(_from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	return _ICompliance.Contract.CanTransfer(&_ICompliance.CallOpts, _from, _to, _amount)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_ICompliance *IComplianceCallerSession) CanTransfer(_from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	return _ICompliance.Contract.CanTransfer(&_ICompliance.CallOpts, _from, _to, _amount)
}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_ICompliance *IComplianceCaller) IsTokenAgent(opts *bind.CallOpts, _agentAddress common.Address) (bool, error) {
	var out []interface{}
	err := _ICompliance.contract.Call(opts, &out, "isTokenAgent", _agentAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_ICompliance *IComplianceSession) IsTokenAgent(_agentAddress common.Address) (bool, error) {
	return _ICompliance.Contract.IsTokenAgent(&_ICompliance.CallOpts, _agentAddress)
}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_ICompliance *IComplianceCallerSession) IsTokenAgent(_agentAddress common.Address) (bool, error) {
	return _ICompliance.Contract.IsTokenAgent(&_ICompliance.CallOpts, _agentAddress)
}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_ICompliance *IComplianceCaller) IsTokenBound(opts *bind.CallOpts, _token common.Address) (bool, error) {
	var out []interface{}
	err := _ICompliance.contract.Call(opts, &out, "isTokenBound", _token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_ICompliance *IComplianceSession) IsTokenBound(_token common.Address) (bool, error) {
	return _ICompliance.Contract.IsTokenBound(&_ICompliance.CallOpts, _token)
}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_ICompliance *IComplianceCallerSession) IsTokenBound(_token common.Address) (bool, error) {
	return _ICompliance.Contract.IsTokenBound(&_ICompliance.CallOpts, _token)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_ICompliance *IComplianceTransactor) AddTokenAgent(opts *bind.TransactOpts, _agentAddress common.Address) (*types.Transaction, error) {
	return _ICompliance.contract.Transact(opts, "addTokenAgent", _agentAddress)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_ICompliance *IComplianceSession) AddTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.AddTokenAgent(&_ICompliance.TransactOpts, _agentAddress)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_ICompliance *IComplianceTransactorSession) AddTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.AddTokenAgent(&_ICompliance.TransactOpts, _agentAddress)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_ICompliance *IComplianceTransactor) BindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _ICompliance.contract.Transact(opts, "bindToken", _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_ICompliance *IComplianceSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.BindToken(&_ICompliance.TransactOpts, _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_ICompliance *IComplianceTransactorSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.BindToken(&_ICompliance.TransactOpts, _token)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_ICompliance *IComplianceTransactor) Created(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.contract.Transact(opts, "created", _to, _amount)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_ICompliance *IComplianceSession) Created(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.Contract.Created(&_ICompliance.TransactOpts, _to, _amount)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_ICompliance *IComplianceTransactorSession) Created(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.Contract.Created(&_ICompliance.TransactOpts, _to, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_ICompliance *IComplianceTransactor) Destroyed(opts *bind.TransactOpts, _from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.contract.Transact(opts, "destroyed", _from, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_ICompliance *IComplianceSession) Destroyed(_from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.Contract.Destroyed(&_ICompliance.TransactOpts, _from, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_ICompliance *IComplianceTransactorSession) Destroyed(_from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.Contract.Destroyed(&_ICompliance.TransactOpts, _from, _amount)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_ICompliance *IComplianceTransactor) RemoveTokenAgent(opts *bind.TransactOpts, _agentAddress common.Address) (*types.Transaction, error) {
	return _ICompliance.contract.Transact(opts, "removeTokenAgent", _agentAddress)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_ICompliance *IComplianceSession) RemoveTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.RemoveTokenAgent(&_ICompliance.TransactOpts, _agentAddress)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_ICompliance *IComplianceTransactorSession) RemoveTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.RemoveTokenAgent(&_ICompliance.TransactOpts, _agentAddress)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_ICompliance *IComplianceTransactor) Transferred(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.contract.Transact(opts, "transferred", _from, _to, _amount)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_ICompliance *IComplianceSession) Transferred(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.Contract.Transferred(&_ICompliance.TransactOpts, _from, _to, _amount)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_ICompliance *IComplianceTransactorSession) Transferred(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _ICompliance.Contract.Transferred(&_ICompliance.TransactOpts, _from, _to, _amount)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_ICompliance *IComplianceTransactor) UnbindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _ICompliance.contract.Transact(opts, "unbindToken", _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_ICompliance *IComplianceSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.UnbindToken(&_ICompliance.TransactOpts, _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_ICompliance *IComplianceTransactorSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _ICompliance.Contract.UnbindToken(&_ICompliance.TransactOpts, _token)
}

// IComplianceTokenAgentAddedIterator is returned from FilterTokenAgentAdded and is used to iterate over the raw logs and unpacked data for TokenAgentAdded events raised by the ICompliance contract.
type IComplianceTokenAgentAddedIterator struct {
	Event *IComplianceTokenAgentAdded // Event containing the contract specifics and raw log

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
func (it *IComplianceTokenAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IComplianceTokenAgentAdded)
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
		it.Event = new(IComplianceTokenAgentAdded)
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
func (it *IComplianceTokenAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IComplianceTokenAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IComplianceTokenAgentAdded represents a TokenAgentAdded event raised by the ICompliance contract.
type IComplianceTokenAgentAdded struct {
	AgentAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTokenAgentAdded is a free log retrieval operation binding the contract event 0xd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d.
//
// Solidity: event TokenAgentAdded(address _agentAddress)
func (_ICompliance *IComplianceFilterer) FilterTokenAgentAdded(opts *bind.FilterOpts) (*IComplianceTokenAgentAddedIterator, error) {

	logs, sub, err := _ICompliance.contract.FilterLogs(opts, "TokenAgentAdded")
	if err != nil {
		return nil, err
	}
	return &IComplianceTokenAgentAddedIterator{contract: _ICompliance.contract, event: "TokenAgentAdded", logs: logs, sub: sub}, nil
}

// WatchTokenAgentAdded is a free log subscription operation binding the contract event 0xd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d.
//
// Solidity: event TokenAgentAdded(address _agentAddress)
func (_ICompliance *IComplianceFilterer) WatchTokenAgentAdded(opts *bind.WatchOpts, sink chan<- *IComplianceTokenAgentAdded) (event.Subscription, error) {

	logs, sub, err := _ICompliance.contract.WatchLogs(opts, "TokenAgentAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IComplianceTokenAgentAdded)
				if err := _ICompliance.contract.UnpackLog(event, "TokenAgentAdded", log); err != nil {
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
func (_ICompliance *IComplianceFilterer) ParseTokenAgentAdded(log types.Log) (*IComplianceTokenAgentAdded, error) {
	event := new(IComplianceTokenAgentAdded)
	if err := _ICompliance.contract.UnpackLog(event, "TokenAgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IComplianceTokenAgentRemovedIterator is returned from FilterTokenAgentRemoved and is used to iterate over the raw logs and unpacked data for TokenAgentRemoved events raised by the ICompliance contract.
type IComplianceTokenAgentRemovedIterator struct {
	Event *IComplianceTokenAgentRemoved // Event containing the contract specifics and raw log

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
func (it *IComplianceTokenAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IComplianceTokenAgentRemoved)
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
		it.Event = new(IComplianceTokenAgentRemoved)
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
func (it *IComplianceTokenAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IComplianceTokenAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IComplianceTokenAgentRemoved represents a TokenAgentRemoved event raised by the ICompliance contract.
type IComplianceTokenAgentRemoved struct {
	AgentAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTokenAgentRemoved is a free log retrieval operation binding the contract event 0x6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a6.
//
// Solidity: event TokenAgentRemoved(address _agentAddress)
func (_ICompliance *IComplianceFilterer) FilterTokenAgentRemoved(opts *bind.FilterOpts) (*IComplianceTokenAgentRemovedIterator, error) {

	logs, sub, err := _ICompliance.contract.FilterLogs(opts, "TokenAgentRemoved")
	if err != nil {
		return nil, err
	}
	return &IComplianceTokenAgentRemovedIterator{contract: _ICompliance.contract, event: "TokenAgentRemoved", logs: logs, sub: sub}, nil
}

// WatchTokenAgentRemoved is a free log subscription operation binding the contract event 0x6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a6.
//
// Solidity: event TokenAgentRemoved(address _agentAddress)
func (_ICompliance *IComplianceFilterer) WatchTokenAgentRemoved(opts *bind.WatchOpts, sink chan<- *IComplianceTokenAgentRemoved) (event.Subscription, error) {

	logs, sub, err := _ICompliance.contract.WatchLogs(opts, "TokenAgentRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IComplianceTokenAgentRemoved)
				if err := _ICompliance.contract.UnpackLog(event, "TokenAgentRemoved", log); err != nil {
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
func (_ICompliance *IComplianceFilterer) ParseTokenAgentRemoved(log types.Log) (*IComplianceTokenAgentRemoved, error) {
	event := new(IComplianceTokenAgentRemoved)
	if err := _ICompliance.contract.UnpackLog(event, "TokenAgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IComplianceTokenBoundIterator is returned from FilterTokenBound and is used to iterate over the raw logs and unpacked data for TokenBound events raised by the ICompliance contract.
type IComplianceTokenBoundIterator struct {
	Event *IComplianceTokenBound // Event containing the contract specifics and raw log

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
func (it *IComplianceTokenBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IComplianceTokenBound)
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
		it.Event = new(IComplianceTokenBound)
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
func (it *IComplianceTokenBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IComplianceTokenBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IComplianceTokenBound represents a TokenBound event raised by the ICompliance contract.
type IComplianceTokenBound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenBound is a free log retrieval operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_ICompliance *IComplianceFilterer) FilterTokenBound(opts *bind.FilterOpts) (*IComplianceTokenBoundIterator, error) {

	logs, sub, err := _ICompliance.contract.FilterLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return &IComplianceTokenBoundIterator{contract: _ICompliance.contract, event: "TokenBound", logs: logs, sub: sub}, nil
}

// WatchTokenBound is a free log subscription operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_ICompliance *IComplianceFilterer) WatchTokenBound(opts *bind.WatchOpts, sink chan<- *IComplianceTokenBound) (event.Subscription, error) {

	logs, sub, err := _ICompliance.contract.WatchLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IComplianceTokenBound)
				if err := _ICompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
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
func (_ICompliance *IComplianceFilterer) ParseTokenBound(log types.Log) (*IComplianceTokenBound, error) {
	event := new(IComplianceTokenBound)
	if err := _ICompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IComplianceTokenUnboundIterator is returned from FilterTokenUnbound and is used to iterate over the raw logs and unpacked data for TokenUnbound events raised by the ICompliance contract.
type IComplianceTokenUnboundIterator struct {
	Event *IComplianceTokenUnbound // Event containing the contract specifics and raw log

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
func (it *IComplianceTokenUnboundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IComplianceTokenUnbound)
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
		it.Event = new(IComplianceTokenUnbound)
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
func (it *IComplianceTokenUnboundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IComplianceTokenUnboundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IComplianceTokenUnbound represents a TokenUnbound event raised by the ICompliance contract.
type IComplianceTokenUnbound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenUnbound is a free log retrieval operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_ICompliance *IComplianceFilterer) FilterTokenUnbound(opts *bind.FilterOpts) (*IComplianceTokenUnboundIterator, error) {

	logs, sub, err := _ICompliance.contract.FilterLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return &IComplianceTokenUnboundIterator{contract: _ICompliance.contract, event: "TokenUnbound", logs: logs, sub: sub}, nil
}

// WatchTokenUnbound is a free log subscription operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_ICompliance *IComplianceFilterer) WatchTokenUnbound(opts *bind.WatchOpts, sink chan<- *IComplianceTokenUnbound) (event.Subscription, error) {

	logs, sub, err := _ICompliance.contract.WatchLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IComplianceTokenUnbound)
				if err := _ICompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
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
func (_ICompliance *IComplianceFilterer) ParseTokenUnbound(log types.Log) (*IComplianceTokenUnbound, error) {
	event := new(IComplianceTokenUnbound)
	if err := _ICompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
