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

// IProxyMetaData contains all meta data concerning the IProxy contract.
var IProxyMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_implementationAuthority\",\"type\":\"address\"}],\"name\":\"ImplementationAuthoritySet\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"getImplementationAuthority\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newImplementationAuthority\",\"type\":\"address\"}],\"name\":\"setImplementationAuthority\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IProxyABI is the input ABI used to generate the binding from.
// Deprecated: Use IProxyMetaData.ABI instead.
var IProxyABI = IProxyMetaData.ABI

// IProxy is an auto generated Go binding around an Ethereum contract.
type IProxy struct {
	IProxyCaller     // Read-only binding to the contract
	IProxyTransactor // Write-only binding to the contract
	IProxyFilterer   // Log filterer for contract events
}

// IProxyCaller is an auto generated read-only Go binding around an Ethereum contract.
type IProxyCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IProxyTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IProxyTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IProxyFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IProxyFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IProxySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IProxySession struct {
	Contract     *IProxy           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IProxyCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IProxyCallerSession struct {
	Contract *IProxyCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// IProxyTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IProxyTransactorSession struct {
	Contract     *IProxyTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IProxyRaw is an auto generated low-level Go binding around an Ethereum contract.
type IProxyRaw struct {
	Contract *IProxy // Generic contract binding to access the raw methods on
}

// IProxyCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IProxyCallerRaw struct {
	Contract *IProxyCaller // Generic read-only contract binding to access the raw methods on
}

// IProxyTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IProxyTransactorRaw struct {
	Contract *IProxyTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIProxy creates a new instance of IProxy, bound to a specific deployed contract.
func NewIProxy(address common.Address, backend bind.ContractBackend) (*IProxy, error) {
	contract, err := bindIProxy(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IProxy{IProxyCaller: IProxyCaller{contract: contract}, IProxyTransactor: IProxyTransactor{contract: contract}, IProxyFilterer: IProxyFilterer{contract: contract}}, nil
}

// NewIProxyCaller creates a new read-only instance of IProxy, bound to a specific deployed contract.
func NewIProxyCaller(address common.Address, caller bind.ContractCaller) (*IProxyCaller, error) {
	contract, err := bindIProxy(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IProxyCaller{contract: contract}, nil
}

// NewIProxyTransactor creates a new write-only instance of IProxy, bound to a specific deployed contract.
func NewIProxyTransactor(address common.Address, transactor bind.ContractTransactor) (*IProxyTransactor, error) {
	contract, err := bindIProxy(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IProxyTransactor{contract: contract}, nil
}

// NewIProxyFilterer creates a new log filterer instance of IProxy, bound to a specific deployed contract.
func NewIProxyFilterer(address common.Address, filterer bind.ContractFilterer) (*IProxyFilterer, error) {
	contract, err := bindIProxy(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IProxyFilterer{contract: contract}, nil
}

// bindIProxy binds a generic wrapper to an already deployed contract.
func bindIProxy(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IProxyMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IProxy *IProxyRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IProxy.Contract.IProxyCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IProxy *IProxyRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IProxy.Contract.IProxyTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IProxy *IProxyRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IProxy.Contract.IProxyTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IProxy *IProxyCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IProxy.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IProxy *IProxyTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IProxy.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IProxy *IProxyTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IProxy.Contract.contract.Transact(opts, method, params...)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_IProxy *IProxyCaller) GetImplementationAuthority(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IProxy.contract.Call(opts, &out, "getImplementationAuthority")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_IProxy *IProxySession) GetImplementationAuthority() (common.Address, error) {
	return _IProxy.Contract.GetImplementationAuthority(&_IProxy.CallOpts)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_IProxy *IProxyCallerSession) GetImplementationAuthority() (common.Address, error) {
	return _IProxy.Contract.GetImplementationAuthority(&_IProxy.CallOpts)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_IProxy *IProxyTransactor) SetImplementationAuthority(opts *bind.TransactOpts, _newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _IProxy.contract.Transact(opts, "setImplementationAuthority", _newImplementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_IProxy *IProxySession) SetImplementationAuthority(_newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _IProxy.Contract.SetImplementationAuthority(&_IProxy.TransactOpts, _newImplementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_IProxy *IProxyTransactorSession) SetImplementationAuthority(_newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _IProxy.Contract.SetImplementationAuthority(&_IProxy.TransactOpts, _newImplementationAuthority)
}

// IProxyImplementationAuthoritySetIterator is returned from FilterImplementationAuthoritySet and is used to iterate over the raw logs and unpacked data for ImplementationAuthoritySet events raised by the IProxy contract.
type IProxyImplementationAuthoritySetIterator struct {
	Event *IProxyImplementationAuthoritySet // Event containing the contract specifics and raw log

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
func (it *IProxyImplementationAuthoritySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IProxyImplementationAuthoritySet)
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
		it.Event = new(IProxyImplementationAuthoritySet)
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
func (it *IProxyImplementationAuthoritySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IProxyImplementationAuthoritySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IProxyImplementationAuthoritySet represents a ImplementationAuthoritySet event raised by the IProxy contract.
type IProxyImplementationAuthoritySet struct {
	ImplementationAuthority common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterImplementationAuthoritySet is a free log retrieval operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_IProxy *IProxyFilterer) FilterImplementationAuthoritySet(opts *bind.FilterOpts, _implementationAuthority []common.Address) (*IProxyImplementationAuthoritySetIterator, error) {

	var _implementationAuthorityRule []interface{}
	for _, _implementationAuthorityItem := range _implementationAuthority {
		_implementationAuthorityRule = append(_implementationAuthorityRule, _implementationAuthorityItem)
	}

	logs, sub, err := _IProxy.contract.FilterLogs(opts, "ImplementationAuthoritySet", _implementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return &IProxyImplementationAuthoritySetIterator{contract: _IProxy.contract, event: "ImplementationAuthoritySet", logs: logs, sub: sub}, nil
}

// WatchImplementationAuthoritySet is a free log subscription operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_IProxy *IProxyFilterer) WatchImplementationAuthoritySet(opts *bind.WatchOpts, sink chan<- *IProxyImplementationAuthoritySet, _implementationAuthority []common.Address) (event.Subscription, error) {

	var _implementationAuthorityRule []interface{}
	for _, _implementationAuthorityItem := range _implementationAuthority {
		_implementationAuthorityRule = append(_implementationAuthorityRule, _implementationAuthorityItem)
	}

	logs, sub, err := _IProxy.contract.WatchLogs(opts, "ImplementationAuthoritySet", _implementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IProxyImplementationAuthoritySet)
				if err := _IProxy.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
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

// ParseImplementationAuthoritySet is a log parse operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_IProxy *IProxyFilterer) ParseImplementationAuthoritySet(log types.Log) (*IProxyImplementationAuthoritySet, error) {
	event := new(IProxyImplementationAuthoritySet)
	if err := _IProxy.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
