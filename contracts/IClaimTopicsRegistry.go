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

// IClaimTopicsRegistryMetaData contains all meta data concerning the IClaimTopicsRegistry contract.
var IClaimTopicsRegistryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"claimTopic\",\"type\":\"uint256\"}],\"name\":\"ClaimTopicAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"claimTopic\",\"type\":\"uint256\"}],\"name\":\"ClaimTopicRemoved\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_claimTopic\",\"type\":\"uint256\"}],\"name\":\"addClaimTopic\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getClaimTopics\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_claimTopic\",\"type\":\"uint256\"}],\"name\":\"removeClaimTopic\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IClaimTopicsRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use IClaimTopicsRegistryMetaData.ABI instead.
var IClaimTopicsRegistryABI = IClaimTopicsRegistryMetaData.ABI

// IClaimTopicsRegistry is an auto generated Go binding around an Ethereum contract.
type IClaimTopicsRegistry struct {
	IClaimTopicsRegistryCaller     // Read-only binding to the contract
	IClaimTopicsRegistryTransactor // Write-only binding to the contract
	IClaimTopicsRegistryFilterer   // Log filterer for contract events
}

// IClaimTopicsRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IClaimTopicsRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IClaimTopicsRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IClaimTopicsRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IClaimTopicsRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IClaimTopicsRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IClaimTopicsRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IClaimTopicsRegistrySession struct {
	Contract     *IClaimTopicsRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// IClaimTopicsRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IClaimTopicsRegistryCallerSession struct {
	Contract *IClaimTopicsRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// IClaimTopicsRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IClaimTopicsRegistryTransactorSession struct {
	Contract     *IClaimTopicsRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// IClaimTopicsRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IClaimTopicsRegistryRaw struct {
	Contract *IClaimTopicsRegistry // Generic contract binding to access the raw methods on
}

// IClaimTopicsRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IClaimTopicsRegistryCallerRaw struct {
	Contract *IClaimTopicsRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// IClaimTopicsRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IClaimTopicsRegistryTransactorRaw struct {
	Contract *IClaimTopicsRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIClaimTopicsRegistry creates a new instance of IClaimTopicsRegistry, bound to a specific deployed contract.
func NewIClaimTopicsRegistry(address common.Address, backend bind.ContractBackend) (*IClaimTopicsRegistry, error) {
	contract, err := bindIClaimTopicsRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IClaimTopicsRegistry{IClaimTopicsRegistryCaller: IClaimTopicsRegistryCaller{contract: contract}, IClaimTopicsRegistryTransactor: IClaimTopicsRegistryTransactor{contract: contract}, IClaimTopicsRegistryFilterer: IClaimTopicsRegistryFilterer{contract: contract}}, nil
}

// NewIClaimTopicsRegistryCaller creates a new read-only instance of IClaimTopicsRegistry, bound to a specific deployed contract.
func NewIClaimTopicsRegistryCaller(address common.Address, caller bind.ContractCaller) (*IClaimTopicsRegistryCaller, error) {
	contract, err := bindIClaimTopicsRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IClaimTopicsRegistryCaller{contract: contract}, nil
}

// NewIClaimTopicsRegistryTransactor creates a new write-only instance of IClaimTopicsRegistry, bound to a specific deployed contract.
func NewIClaimTopicsRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*IClaimTopicsRegistryTransactor, error) {
	contract, err := bindIClaimTopicsRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IClaimTopicsRegistryTransactor{contract: contract}, nil
}

// NewIClaimTopicsRegistryFilterer creates a new log filterer instance of IClaimTopicsRegistry, bound to a specific deployed contract.
func NewIClaimTopicsRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*IClaimTopicsRegistryFilterer, error) {
	contract, err := bindIClaimTopicsRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IClaimTopicsRegistryFilterer{contract: contract}, nil
}

// bindIClaimTopicsRegistry binds a generic wrapper to an already deployed contract.
func bindIClaimTopicsRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IClaimTopicsRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IClaimTopicsRegistry *IClaimTopicsRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IClaimTopicsRegistry.Contract.IClaimTopicsRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IClaimTopicsRegistry *IClaimTopicsRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.IClaimTopicsRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IClaimTopicsRegistry *IClaimTopicsRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.IClaimTopicsRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IClaimTopicsRegistry *IClaimTopicsRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IClaimTopicsRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IClaimTopicsRegistry *IClaimTopicsRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IClaimTopicsRegistry *IClaimTopicsRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.contract.Transact(opts, method, params...)
}

// GetClaimTopics is a free data retrieval call binding the contract method 0xdf09d604.
//
// Solidity: function getClaimTopics() view returns(uint256[])
func (_IClaimTopicsRegistry *IClaimTopicsRegistryCaller) GetClaimTopics(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _IClaimTopicsRegistry.contract.Call(opts, &out, "getClaimTopics")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetClaimTopics is a free data retrieval call binding the contract method 0xdf09d604.
//
// Solidity: function getClaimTopics() view returns(uint256[])
func (_IClaimTopicsRegistry *IClaimTopicsRegistrySession) GetClaimTopics() ([]*big.Int, error) {
	return _IClaimTopicsRegistry.Contract.GetClaimTopics(&_IClaimTopicsRegistry.CallOpts)
}

// GetClaimTopics is a free data retrieval call binding the contract method 0xdf09d604.
//
// Solidity: function getClaimTopics() view returns(uint256[])
func (_IClaimTopicsRegistry *IClaimTopicsRegistryCallerSession) GetClaimTopics() ([]*big.Int, error) {
	return _IClaimTopicsRegistry.Contract.GetClaimTopics(&_IClaimTopicsRegistry.CallOpts)
}

// AddClaimTopic is a paid mutator transaction binding the contract method 0xc7b22551.
//
// Solidity: function addClaimTopic(uint256 _claimTopic) returns()
func (_IClaimTopicsRegistry *IClaimTopicsRegistryTransactor) AddClaimTopic(opts *bind.TransactOpts, _claimTopic *big.Int) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.contract.Transact(opts, "addClaimTopic", _claimTopic)
}

// AddClaimTopic is a paid mutator transaction binding the contract method 0xc7b22551.
//
// Solidity: function addClaimTopic(uint256 _claimTopic) returns()
func (_IClaimTopicsRegistry *IClaimTopicsRegistrySession) AddClaimTopic(_claimTopic *big.Int) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.AddClaimTopic(&_IClaimTopicsRegistry.TransactOpts, _claimTopic)
}

// AddClaimTopic is a paid mutator transaction binding the contract method 0xc7b22551.
//
// Solidity: function addClaimTopic(uint256 _claimTopic) returns()
func (_IClaimTopicsRegistry *IClaimTopicsRegistryTransactorSession) AddClaimTopic(_claimTopic *big.Int) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.AddClaimTopic(&_IClaimTopicsRegistry.TransactOpts, _claimTopic)
}

// RemoveClaimTopic is a paid mutator transaction binding the contract method 0x08297846.
//
// Solidity: function removeClaimTopic(uint256 _claimTopic) returns()
func (_IClaimTopicsRegistry *IClaimTopicsRegistryTransactor) RemoveClaimTopic(opts *bind.TransactOpts, _claimTopic *big.Int) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.contract.Transact(opts, "removeClaimTopic", _claimTopic)
}

// RemoveClaimTopic is a paid mutator transaction binding the contract method 0x08297846.
//
// Solidity: function removeClaimTopic(uint256 _claimTopic) returns()
func (_IClaimTopicsRegistry *IClaimTopicsRegistrySession) RemoveClaimTopic(_claimTopic *big.Int) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.RemoveClaimTopic(&_IClaimTopicsRegistry.TransactOpts, _claimTopic)
}

// RemoveClaimTopic is a paid mutator transaction binding the contract method 0x08297846.
//
// Solidity: function removeClaimTopic(uint256 _claimTopic) returns()
func (_IClaimTopicsRegistry *IClaimTopicsRegistryTransactorSession) RemoveClaimTopic(_claimTopic *big.Int) (*types.Transaction, error) {
	return _IClaimTopicsRegistry.Contract.RemoveClaimTopic(&_IClaimTopicsRegistry.TransactOpts, _claimTopic)
}

// IClaimTopicsRegistryClaimTopicAddedIterator is returned from FilterClaimTopicAdded and is used to iterate over the raw logs and unpacked data for ClaimTopicAdded events raised by the IClaimTopicsRegistry contract.
type IClaimTopicsRegistryClaimTopicAddedIterator struct {
	Event *IClaimTopicsRegistryClaimTopicAdded // Event containing the contract specifics and raw log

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
func (it *IClaimTopicsRegistryClaimTopicAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimTopicsRegistryClaimTopicAdded)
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
		it.Event = new(IClaimTopicsRegistryClaimTopicAdded)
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
func (it *IClaimTopicsRegistryClaimTopicAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimTopicsRegistryClaimTopicAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimTopicsRegistryClaimTopicAdded represents a ClaimTopicAdded event raised by the IClaimTopicsRegistry contract.
type IClaimTopicsRegistryClaimTopicAdded struct {
	ClaimTopic *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterClaimTopicAdded is a free log retrieval operation binding the contract event 0x01c928b7f7ade2949e92366aa9454dbef3a416b731cf6ec786ba9595bbd814d6.
//
// Solidity: event ClaimTopicAdded(uint256 indexed claimTopic)
func (_IClaimTopicsRegistry *IClaimTopicsRegistryFilterer) FilterClaimTopicAdded(opts *bind.FilterOpts, claimTopic []*big.Int) (*IClaimTopicsRegistryClaimTopicAddedIterator, error) {

	var claimTopicRule []interface{}
	for _, claimTopicItem := range claimTopic {
		claimTopicRule = append(claimTopicRule, claimTopicItem)
	}

	logs, sub, err := _IClaimTopicsRegistry.contract.FilterLogs(opts, "ClaimTopicAdded", claimTopicRule)
	if err != nil {
		return nil, err
	}
	return &IClaimTopicsRegistryClaimTopicAddedIterator{contract: _IClaimTopicsRegistry.contract, event: "ClaimTopicAdded", logs: logs, sub: sub}, nil
}

// WatchClaimTopicAdded is a free log subscription operation binding the contract event 0x01c928b7f7ade2949e92366aa9454dbef3a416b731cf6ec786ba9595bbd814d6.
//
// Solidity: event ClaimTopicAdded(uint256 indexed claimTopic)
func (_IClaimTopicsRegistry *IClaimTopicsRegistryFilterer) WatchClaimTopicAdded(opts *bind.WatchOpts, sink chan<- *IClaimTopicsRegistryClaimTopicAdded, claimTopic []*big.Int) (event.Subscription, error) {

	var claimTopicRule []interface{}
	for _, claimTopicItem := range claimTopic {
		claimTopicRule = append(claimTopicRule, claimTopicItem)
	}

	logs, sub, err := _IClaimTopicsRegistry.contract.WatchLogs(opts, "ClaimTopicAdded", claimTopicRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimTopicsRegistryClaimTopicAdded)
				if err := _IClaimTopicsRegistry.contract.UnpackLog(event, "ClaimTopicAdded", log); err != nil {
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

// ParseClaimTopicAdded is a log parse operation binding the contract event 0x01c928b7f7ade2949e92366aa9454dbef3a416b731cf6ec786ba9595bbd814d6.
//
// Solidity: event ClaimTopicAdded(uint256 indexed claimTopic)
func (_IClaimTopicsRegistry *IClaimTopicsRegistryFilterer) ParseClaimTopicAdded(log types.Log) (*IClaimTopicsRegistryClaimTopicAdded, error) {
	event := new(IClaimTopicsRegistryClaimTopicAdded)
	if err := _IClaimTopicsRegistry.contract.UnpackLog(event, "ClaimTopicAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimTopicsRegistryClaimTopicRemovedIterator is returned from FilterClaimTopicRemoved and is used to iterate over the raw logs and unpacked data for ClaimTopicRemoved events raised by the IClaimTopicsRegistry contract.
type IClaimTopicsRegistryClaimTopicRemovedIterator struct {
	Event *IClaimTopicsRegistryClaimTopicRemoved // Event containing the contract specifics and raw log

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
func (it *IClaimTopicsRegistryClaimTopicRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimTopicsRegistryClaimTopicRemoved)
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
		it.Event = new(IClaimTopicsRegistryClaimTopicRemoved)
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
func (it *IClaimTopicsRegistryClaimTopicRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimTopicsRegistryClaimTopicRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimTopicsRegistryClaimTopicRemoved represents a ClaimTopicRemoved event raised by the IClaimTopicsRegistry contract.
type IClaimTopicsRegistryClaimTopicRemoved struct {
	ClaimTopic *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterClaimTopicRemoved is a free log retrieval operation binding the contract event 0x0b1381093c776453c1bbe54fd68be1b235c65db61d099cb50d194b2991e0eec5.
//
// Solidity: event ClaimTopicRemoved(uint256 indexed claimTopic)
func (_IClaimTopicsRegistry *IClaimTopicsRegistryFilterer) FilterClaimTopicRemoved(opts *bind.FilterOpts, claimTopic []*big.Int) (*IClaimTopicsRegistryClaimTopicRemovedIterator, error) {

	var claimTopicRule []interface{}
	for _, claimTopicItem := range claimTopic {
		claimTopicRule = append(claimTopicRule, claimTopicItem)
	}

	logs, sub, err := _IClaimTopicsRegistry.contract.FilterLogs(opts, "ClaimTopicRemoved", claimTopicRule)
	if err != nil {
		return nil, err
	}
	return &IClaimTopicsRegistryClaimTopicRemovedIterator{contract: _IClaimTopicsRegistry.contract, event: "ClaimTopicRemoved", logs: logs, sub: sub}, nil
}

// WatchClaimTopicRemoved is a free log subscription operation binding the contract event 0x0b1381093c776453c1bbe54fd68be1b235c65db61d099cb50d194b2991e0eec5.
//
// Solidity: event ClaimTopicRemoved(uint256 indexed claimTopic)
func (_IClaimTopicsRegistry *IClaimTopicsRegistryFilterer) WatchClaimTopicRemoved(opts *bind.WatchOpts, sink chan<- *IClaimTopicsRegistryClaimTopicRemoved, claimTopic []*big.Int) (event.Subscription, error) {

	var claimTopicRule []interface{}
	for _, claimTopicItem := range claimTopic {
		claimTopicRule = append(claimTopicRule, claimTopicItem)
	}

	logs, sub, err := _IClaimTopicsRegistry.contract.WatchLogs(opts, "ClaimTopicRemoved", claimTopicRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimTopicsRegistryClaimTopicRemoved)
				if err := _IClaimTopicsRegistry.contract.UnpackLog(event, "ClaimTopicRemoved", log); err != nil {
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

// ParseClaimTopicRemoved is a log parse operation binding the contract event 0x0b1381093c776453c1bbe54fd68be1b235c65db61d099cb50d194b2991e0eec5.
//
// Solidity: event ClaimTopicRemoved(uint256 indexed claimTopic)
func (_IClaimTopicsRegistry *IClaimTopicsRegistryFilterer) ParseClaimTopicRemoved(log types.Log) (*IClaimTopicsRegistryClaimTopicRemoved, error) {
	event := new(IClaimTopicsRegistryClaimTopicRemoved)
	if err := _IClaimTopicsRegistry.contract.UnpackLog(event, "ClaimTopicRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
