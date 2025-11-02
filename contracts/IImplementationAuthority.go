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

// IImplementationAuthorityMetaData contains all meta data concerning the IImplementationAuthority contract.
var IImplementationAuthorityMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAddress\",\"type\":\"address\"}],\"name\":\"UpdatedImplementation\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"getImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newImplementation\",\"type\":\"address\"}],\"name\":\"updateImplementation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IImplementationAuthorityABI is the input ABI used to generate the binding from.
// Deprecated: Use IImplementationAuthorityMetaData.ABI instead.
var IImplementationAuthorityABI = IImplementationAuthorityMetaData.ABI

// IImplementationAuthority is an auto generated Go binding around an Ethereum contract.
type IImplementationAuthority struct {
	IImplementationAuthorityCaller     // Read-only binding to the contract
	IImplementationAuthorityTransactor // Write-only binding to the contract
	IImplementationAuthorityFilterer   // Log filterer for contract events
}

// IImplementationAuthorityCaller is an auto generated read-only Go binding around an Ethereum contract.
type IImplementationAuthorityCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IImplementationAuthorityTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IImplementationAuthorityTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IImplementationAuthorityFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IImplementationAuthorityFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IImplementationAuthoritySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IImplementationAuthoritySession struct {
	Contract     *IImplementationAuthority // Generic contract binding to set the session for
	CallOpts     bind.CallOpts             // Call options to use throughout this session
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// IImplementationAuthorityCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IImplementationAuthorityCallerSession struct {
	Contract *IImplementationAuthorityCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                   // Call options to use throughout this session
}

// IImplementationAuthorityTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IImplementationAuthorityTransactorSession struct {
	Contract     *IImplementationAuthorityTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                   // Transaction auth options to use throughout this session
}

// IImplementationAuthorityRaw is an auto generated low-level Go binding around an Ethereum contract.
type IImplementationAuthorityRaw struct {
	Contract *IImplementationAuthority // Generic contract binding to access the raw methods on
}

// IImplementationAuthorityCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IImplementationAuthorityCallerRaw struct {
	Contract *IImplementationAuthorityCaller // Generic read-only contract binding to access the raw methods on
}

// IImplementationAuthorityTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IImplementationAuthorityTransactorRaw struct {
	Contract *IImplementationAuthorityTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIImplementationAuthority creates a new instance of IImplementationAuthority, bound to a specific deployed contract.
func NewIImplementationAuthority(address common.Address, backend bind.ContractBackend) (*IImplementationAuthority, error) {
	contract, err := bindIImplementationAuthority(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IImplementationAuthority{IImplementationAuthorityCaller: IImplementationAuthorityCaller{contract: contract}, IImplementationAuthorityTransactor: IImplementationAuthorityTransactor{contract: contract}, IImplementationAuthorityFilterer: IImplementationAuthorityFilterer{contract: contract}}, nil
}

// NewIImplementationAuthorityCaller creates a new read-only instance of IImplementationAuthority, bound to a specific deployed contract.
func NewIImplementationAuthorityCaller(address common.Address, caller bind.ContractCaller) (*IImplementationAuthorityCaller, error) {
	contract, err := bindIImplementationAuthority(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IImplementationAuthorityCaller{contract: contract}, nil
}

// NewIImplementationAuthorityTransactor creates a new write-only instance of IImplementationAuthority, bound to a specific deployed contract.
func NewIImplementationAuthorityTransactor(address common.Address, transactor bind.ContractTransactor) (*IImplementationAuthorityTransactor, error) {
	contract, err := bindIImplementationAuthority(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IImplementationAuthorityTransactor{contract: contract}, nil
}

// NewIImplementationAuthorityFilterer creates a new log filterer instance of IImplementationAuthority, bound to a specific deployed contract.
func NewIImplementationAuthorityFilterer(address common.Address, filterer bind.ContractFilterer) (*IImplementationAuthorityFilterer, error) {
	contract, err := bindIImplementationAuthority(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IImplementationAuthorityFilterer{contract: contract}, nil
}

// bindIImplementationAuthority binds a generic wrapper to an already deployed contract.
func bindIImplementationAuthority(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IImplementationAuthorityMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IImplementationAuthority *IImplementationAuthorityRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IImplementationAuthority.Contract.IImplementationAuthorityCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IImplementationAuthority *IImplementationAuthorityRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IImplementationAuthority.Contract.IImplementationAuthorityTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IImplementationAuthority *IImplementationAuthorityRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IImplementationAuthority.Contract.IImplementationAuthorityTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IImplementationAuthority *IImplementationAuthorityCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IImplementationAuthority.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IImplementationAuthority *IImplementationAuthorityTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IImplementationAuthority.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IImplementationAuthority *IImplementationAuthorityTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IImplementationAuthority.Contract.contract.Transact(opts, method, params...)
}

// GetImplementation is a free data retrieval call binding the contract method 0xaaf10f42.
//
// Solidity: function getImplementation() view returns(address)
func (_IImplementationAuthority *IImplementationAuthorityCaller) GetImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IImplementationAuthority.contract.Call(opts, &out, "getImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetImplementation is a free data retrieval call binding the contract method 0xaaf10f42.
//
// Solidity: function getImplementation() view returns(address)
func (_IImplementationAuthority *IImplementationAuthoritySession) GetImplementation() (common.Address, error) {
	return _IImplementationAuthority.Contract.GetImplementation(&_IImplementationAuthority.CallOpts)
}

// GetImplementation is a free data retrieval call binding the contract method 0xaaf10f42.
//
// Solidity: function getImplementation() view returns(address)
func (_IImplementationAuthority *IImplementationAuthorityCallerSession) GetImplementation() (common.Address, error) {
	return _IImplementationAuthority.Contract.GetImplementation(&_IImplementationAuthority.CallOpts)
}

// UpdateImplementation is a paid mutator transaction binding the contract method 0x025b22bc.
//
// Solidity: function updateImplementation(address _newImplementation) returns()
func (_IImplementationAuthority *IImplementationAuthorityTransactor) UpdateImplementation(opts *bind.TransactOpts, _newImplementation common.Address) (*types.Transaction, error) {
	return _IImplementationAuthority.contract.Transact(opts, "updateImplementation", _newImplementation)
}

// UpdateImplementation is a paid mutator transaction binding the contract method 0x025b22bc.
//
// Solidity: function updateImplementation(address _newImplementation) returns()
func (_IImplementationAuthority *IImplementationAuthoritySession) UpdateImplementation(_newImplementation common.Address) (*types.Transaction, error) {
	return _IImplementationAuthority.Contract.UpdateImplementation(&_IImplementationAuthority.TransactOpts, _newImplementation)
}

// UpdateImplementation is a paid mutator transaction binding the contract method 0x025b22bc.
//
// Solidity: function updateImplementation(address _newImplementation) returns()
func (_IImplementationAuthority *IImplementationAuthorityTransactorSession) UpdateImplementation(_newImplementation common.Address) (*types.Transaction, error) {
	return _IImplementationAuthority.Contract.UpdateImplementation(&_IImplementationAuthority.TransactOpts, _newImplementation)
}

// IImplementationAuthorityUpdatedImplementationIterator is returned from FilterUpdatedImplementation and is used to iterate over the raw logs and unpacked data for UpdatedImplementation events raised by the IImplementationAuthority contract.
type IImplementationAuthorityUpdatedImplementationIterator struct {
	Event *IImplementationAuthorityUpdatedImplementation // Event containing the contract specifics and raw log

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
func (it *IImplementationAuthorityUpdatedImplementationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IImplementationAuthorityUpdatedImplementation)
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
		it.Event = new(IImplementationAuthorityUpdatedImplementation)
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
func (it *IImplementationAuthorityUpdatedImplementationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IImplementationAuthorityUpdatedImplementationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IImplementationAuthorityUpdatedImplementation represents a UpdatedImplementation event raised by the IImplementationAuthority contract.
type IImplementationAuthorityUpdatedImplementation struct {
	NewAddress common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterUpdatedImplementation is a free log retrieval operation binding the contract event 0x87c4e67a766ffddda27f441d63853a36ae64fbb07775a7c59d395e064b204eeb.
//
// Solidity: event UpdatedImplementation(address newAddress)
func (_IImplementationAuthority *IImplementationAuthorityFilterer) FilterUpdatedImplementation(opts *bind.FilterOpts) (*IImplementationAuthorityUpdatedImplementationIterator, error) {

	logs, sub, err := _IImplementationAuthority.contract.FilterLogs(opts, "UpdatedImplementation")
	if err != nil {
		return nil, err
	}
	return &IImplementationAuthorityUpdatedImplementationIterator{contract: _IImplementationAuthority.contract, event: "UpdatedImplementation", logs: logs, sub: sub}, nil
}

// WatchUpdatedImplementation is a free log subscription operation binding the contract event 0x87c4e67a766ffddda27f441d63853a36ae64fbb07775a7c59d395e064b204eeb.
//
// Solidity: event UpdatedImplementation(address newAddress)
func (_IImplementationAuthority *IImplementationAuthorityFilterer) WatchUpdatedImplementation(opts *bind.WatchOpts, sink chan<- *IImplementationAuthorityUpdatedImplementation) (event.Subscription, error) {

	logs, sub, err := _IImplementationAuthority.contract.WatchLogs(opts, "UpdatedImplementation")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IImplementationAuthorityUpdatedImplementation)
				if err := _IImplementationAuthority.contract.UnpackLog(event, "UpdatedImplementation", log); err != nil {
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

// ParseUpdatedImplementation is a log parse operation binding the contract event 0x87c4e67a766ffddda27f441d63853a36ae64fbb07775a7c59d395e064b204eeb.
//
// Solidity: event UpdatedImplementation(address newAddress)
func (_IImplementationAuthority *IImplementationAuthorityFilterer) ParseUpdatedImplementation(log types.Log) (*IImplementationAuthorityUpdatedImplementation, error) {
	event := new(IImplementationAuthorityUpdatedImplementation)
	if err := _IImplementationAuthority.contract.UnpackLog(event, "UpdatedImplementation", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
