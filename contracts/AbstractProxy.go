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

// AbstractProxyMetaData contains all meta data concerning the AbstractProxy contract.
var AbstractProxyMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_implementationAuthority\",\"type\":\"address\"}],\"name\":\"ImplementationAuthoritySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"getImplementationAuthority\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newImplementationAuthority\",\"type\":\"address\"}],\"name\":\"setImplementationAuthority\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// AbstractProxyABI is the input ABI used to generate the binding from.
// Deprecated: Use AbstractProxyMetaData.ABI instead.
var AbstractProxyABI = AbstractProxyMetaData.ABI

// AbstractProxy is an auto generated Go binding around an Ethereum contract.
type AbstractProxy struct {
	AbstractProxyCaller     // Read-only binding to the contract
	AbstractProxyTransactor // Write-only binding to the contract
	AbstractProxyFilterer   // Log filterer for contract events
}

// AbstractProxyCaller is an auto generated read-only Go binding around an Ethereum contract.
type AbstractProxyCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbstractProxyTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AbstractProxyTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbstractProxyFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AbstractProxyFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbstractProxySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AbstractProxySession struct {
	Contract     *AbstractProxy    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AbstractProxyCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AbstractProxyCallerSession struct {
	Contract *AbstractProxyCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// AbstractProxyTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AbstractProxyTransactorSession struct {
	Contract     *AbstractProxyTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// AbstractProxyRaw is an auto generated low-level Go binding around an Ethereum contract.
type AbstractProxyRaw struct {
	Contract *AbstractProxy // Generic contract binding to access the raw methods on
}

// AbstractProxyCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AbstractProxyCallerRaw struct {
	Contract *AbstractProxyCaller // Generic read-only contract binding to access the raw methods on
}

// AbstractProxyTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AbstractProxyTransactorRaw struct {
	Contract *AbstractProxyTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAbstractProxy creates a new instance of AbstractProxy, bound to a specific deployed contract.
func NewAbstractProxy(address common.Address, backend bind.ContractBackend) (*AbstractProxy, error) {
	contract, err := bindAbstractProxy(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AbstractProxy{AbstractProxyCaller: AbstractProxyCaller{contract: contract}, AbstractProxyTransactor: AbstractProxyTransactor{contract: contract}, AbstractProxyFilterer: AbstractProxyFilterer{contract: contract}}, nil
}

// NewAbstractProxyCaller creates a new read-only instance of AbstractProxy, bound to a specific deployed contract.
func NewAbstractProxyCaller(address common.Address, caller bind.ContractCaller) (*AbstractProxyCaller, error) {
	contract, err := bindAbstractProxy(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AbstractProxyCaller{contract: contract}, nil
}

// NewAbstractProxyTransactor creates a new write-only instance of AbstractProxy, bound to a specific deployed contract.
func NewAbstractProxyTransactor(address common.Address, transactor bind.ContractTransactor) (*AbstractProxyTransactor, error) {
	contract, err := bindAbstractProxy(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AbstractProxyTransactor{contract: contract}, nil
}

// NewAbstractProxyFilterer creates a new log filterer instance of AbstractProxy, bound to a specific deployed contract.
func NewAbstractProxyFilterer(address common.Address, filterer bind.ContractFilterer) (*AbstractProxyFilterer, error) {
	contract, err := bindAbstractProxy(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AbstractProxyFilterer{contract: contract}, nil
}

// bindAbstractProxy binds a generic wrapper to an already deployed contract.
func bindAbstractProxy(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AbstractProxyMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbstractProxy *AbstractProxyRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbstractProxy.Contract.AbstractProxyCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbstractProxy *AbstractProxyRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbstractProxy.Contract.AbstractProxyTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbstractProxy *AbstractProxyRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbstractProxy.Contract.AbstractProxyTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbstractProxy *AbstractProxyCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbstractProxy.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbstractProxy *AbstractProxyTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbstractProxy.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbstractProxy *AbstractProxyTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbstractProxy.Contract.contract.Transact(opts, method, params...)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_AbstractProxy *AbstractProxyCaller) GetImplementationAuthority(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbstractProxy.contract.Call(opts, &out, "getImplementationAuthority")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_AbstractProxy *AbstractProxySession) GetImplementationAuthority() (common.Address, error) {
	return _AbstractProxy.Contract.GetImplementationAuthority(&_AbstractProxy.CallOpts)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_AbstractProxy *AbstractProxyCallerSession) GetImplementationAuthority() (common.Address, error) {
	return _AbstractProxy.Contract.GetImplementationAuthority(&_AbstractProxy.CallOpts)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_AbstractProxy *AbstractProxyTransactor) SetImplementationAuthority(opts *bind.TransactOpts, _newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _AbstractProxy.contract.Transact(opts, "setImplementationAuthority", _newImplementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_AbstractProxy *AbstractProxySession) SetImplementationAuthority(_newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _AbstractProxy.Contract.SetImplementationAuthority(&_AbstractProxy.TransactOpts, _newImplementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_AbstractProxy *AbstractProxyTransactorSession) SetImplementationAuthority(_newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _AbstractProxy.Contract.SetImplementationAuthority(&_AbstractProxy.TransactOpts, _newImplementationAuthority)
}

// AbstractProxyImplementationAuthoritySetIterator is returned from FilterImplementationAuthoritySet and is used to iterate over the raw logs and unpacked data for ImplementationAuthoritySet events raised by the AbstractProxy contract.
type AbstractProxyImplementationAuthoritySetIterator struct {
	Event *AbstractProxyImplementationAuthoritySet // Event containing the contract specifics and raw log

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
func (it *AbstractProxyImplementationAuthoritySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractProxyImplementationAuthoritySet)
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
		it.Event = new(AbstractProxyImplementationAuthoritySet)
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
func (it *AbstractProxyImplementationAuthoritySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractProxyImplementationAuthoritySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractProxyImplementationAuthoritySet represents a ImplementationAuthoritySet event raised by the AbstractProxy contract.
type AbstractProxyImplementationAuthoritySet struct {
	ImplementationAuthority common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterImplementationAuthoritySet is a free log retrieval operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_AbstractProxy *AbstractProxyFilterer) FilterImplementationAuthoritySet(opts *bind.FilterOpts, _implementationAuthority []common.Address) (*AbstractProxyImplementationAuthoritySetIterator, error) {

	var _implementationAuthorityRule []interface{}
	for _, _implementationAuthorityItem := range _implementationAuthority {
		_implementationAuthorityRule = append(_implementationAuthorityRule, _implementationAuthorityItem)
	}

	logs, sub, err := _AbstractProxy.contract.FilterLogs(opts, "ImplementationAuthoritySet", _implementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return &AbstractProxyImplementationAuthoritySetIterator{contract: _AbstractProxy.contract, event: "ImplementationAuthoritySet", logs: logs, sub: sub}, nil
}

// WatchImplementationAuthoritySet is a free log subscription operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_AbstractProxy *AbstractProxyFilterer) WatchImplementationAuthoritySet(opts *bind.WatchOpts, sink chan<- *AbstractProxyImplementationAuthoritySet, _implementationAuthority []common.Address) (event.Subscription, error) {

	var _implementationAuthorityRule []interface{}
	for _, _implementationAuthorityItem := range _implementationAuthority {
		_implementationAuthorityRule = append(_implementationAuthorityRule, _implementationAuthorityItem)
	}

	logs, sub, err := _AbstractProxy.contract.WatchLogs(opts, "ImplementationAuthoritySet", _implementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractProxyImplementationAuthoritySet)
				if err := _AbstractProxy.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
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
func (_AbstractProxy *AbstractProxyFilterer) ParseImplementationAuthoritySet(log types.Log) (*AbstractProxyImplementationAuthoritySet, error) {
	event := new(AbstractProxyImplementationAuthoritySet)
	if err := _AbstractProxy.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbstractProxyInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the AbstractProxy contract.
type AbstractProxyInitializedIterator struct {
	Event *AbstractProxyInitialized // Event containing the contract specifics and raw log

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
func (it *AbstractProxyInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractProxyInitialized)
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
		it.Event = new(AbstractProxyInitialized)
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
func (it *AbstractProxyInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractProxyInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractProxyInitialized represents a Initialized event raised by the AbstractProxy contract.
type AbstractProxyInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AbstractProxy *AbstractProxyFilterer) FilterInitialized(opts *bind.FilterOpts) (*AbstractProxyInitializedIterator, error) {

	logs, sub, err := _AbstractProxy.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AbstractProxyInitializedIterator{contract: _AbstractProxy.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AbstractProxy *AbstractProxyFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AbstractProxyInitialized) (event.Subscription, error) {

	logs, sub, err := _AbstractProxy.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractProxyInitialized)
				if err := _AbstractProxy.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_AbstractProxy *AbstractProxyFilterer) ParseInitialized(log types.Log) (*AbstractProxyInitialized, error) {
	event := new(AbstractProxyInitialized)
	if err := _AbstractProxy.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
