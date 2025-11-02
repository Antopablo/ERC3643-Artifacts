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

// IIAFactoryMetaData contains all meta data concerning the IIAFactory contract.
var IIAFactoryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_ia\",\"type\":\"address\"}],\"name\":\"ImplementationAuthorityDeployed\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"deployIA\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_ia\",\"type\":\"address\"}],\"name\":\"deployedByFactory\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IIAFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use IIAFactoryMetaData.ABI instead.
var IIAFactoryABI = IIAFactoryMetaData.ABI

// IIAFactory is an auto generated Go binding around an Ethereum contract.
type IIAFactory struct {
	IIAFactoryCaller     // Read-only binding to the contract
	IIAFactoryTransactor // Write-only binding to the contract
	IIAFactoryFilterer   // Log filterer for contract events
}

// IIAFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IIAFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIAFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IIAFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIAFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IIAFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIAFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IIAFactorySession struct {
	Contract     *IIAFactory       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IIAFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IIAFactoryCallerSession struct {
	Contract *IIAFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// IIAFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IIAFactoryTransactorSession struct {
	Contract     *IIAFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// IIAFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IIAFactoryRaw struct {
	Contract *IIAFactory // Generic contract binding to access the raw methods on
}

// IIAFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IIAFactoryCallerRaw struct {
	Contract *IIAFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// IIAFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IIAFactoryTransactorRaw struct {
	Contract *IIAFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIIAFactory creates a new instance of IIAFactory, bound to a specific deployed contract.
func NewIIAFactory(address common.Address, backend bind.ContractBackend) (*IIAFactory, error) {
	contract, err := bindIIAFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IIAFactory{IIAFactoryCaller: IIAFactoryCaller{contract: contract}, IIAFactoryTransactor: IIAFactoryTransactor{contract: contract}, IIAFactoryFilterer: IIAFactoryFilterer{contract: contract}}, nil
}

// NewIIAFactoryCaller creates a new read-only instance of IIAFactory, bound to a specific deployed contract.
func NewIIAFactoryCaller(address common.Address, caller bind.ContractCaller) (*IIAFactoryCaller, error) {
	contract, err := bindIIAFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IIAFactoryCaller{contract: contract}, nil
}

// NewIIAFactoryTransactor creates a new write-only instance of IIAFactory, bound to a specific deployed contract.
func NewIIAFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*IIAFactoryTransactor, error) {
	contract, err := bindIIAFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IIAFactoryTransactor{contract: contract}, nil
}

// NewIIAFactoryFilterer creates a new log filterer instance of IIAFactory, bound to a specific deployed contract.
func NewIIAFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*IIAFactoryFilterer, error) {
	contract, err := bindIIAFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IIAFactoryFilterer{contract: contract}, nil
}

// bindIIAFactory binds a generic wrapper to an already deployed contract.
func bindIIAFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IIAFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIAFactory *IIAFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIAFactory.Contract.IIAFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIAFactory *IIAFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIAFactory.Contract.IIAFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIAFactory *IIAFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIAFactory.Contract.IIAFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIAFactory *IIAFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIAFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIAFactory *IIAFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIAFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIAFactory *IIAFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIAFactory.Contract.contract.Transact(opts, method, params...)
}

// DeployedByFactory is a free data retrieval call binding the contract method 0xde87aeeb.
//
// Solidity: function deployedByFactory(address _ia) view returns(bool)
func (_IIAFactory *IIAFactoryCaller) DeployedByFactory(opts *bind.CallOpts, _ia common.Address) (bool, error) {
	var out []interface{}
	err := _IIAFactory.contract.Call(opts, &out, "deployedByFactory", _ia)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// DeployedByFactory is a free data retrieval call binding the contract method 0xde87aeeb.
//
// Solidity: function deployedByFactory(address _ia) view returns(bool)
func (_IIAFactory *IIAFactorySession) DeployedByFactory(_ia common.Address) (bool, error) {
	return _IIAFactory.Contract.DeployedByFactory(&_IIAFactory.CallOpts, _ia)
}

// DeployedByFactory is a free data retrieval call binding the contract method 0xde87aeeb.
//
// Solidity: function deployedByFactory(address _ia) view returns(bool)
func (_IIAFactory *IIAFactoryCallerSession) DeployedByFactory(_ia common.Address) (bool, error) {
	return _IIAFactory.Contract.DeployedByFactory(&_IIAFactory.CallOpts, _ia)
}

// DeployIA is a paid mutator transaction binding the contract method 0x52f1431b.
//
// Solidity: function deployIA(address _token) returns(address)
func (_IIAFactory *IIAFactoryTransactor) DeployIA(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _IIAFactory.contract.Transact(opts, "deployIA", _token)
}

// DeployIA is a paid mutator transaction binding the contract method 0x52f1431b.
//
// Solidity: function deployIA(address _token) returns(address)
func (_IIAFactory *IIAFactorySession) DeployIA(_token common.Address) (*types.Transaction, error) {
	return _IIAFactory.Contract.DeployIA(&_IIAFactory.TransactOpts, _token)
}

// DeployIA is a paid mutator transaction binding the contract method 0x52f1431b.
//
// Solidity: function deployIA(address _token) returns(address)
func (_IIAFactory *IIAFactoryTransactorSession) DeployIA(_token common.Address) (*types.Transaction, error) {
	return _IIAFactory.Contract.DeployIA(&_IIAFactory.TransactOpts, _token)
}

// IIAFactoryImplementationAuthorityDeployedIterator is returned from FilterImplementationAuthorityDeployed and is used to iterate over the raw logs and unpacked data for ImplementationAuthorityDeployed events raised by the IIAFactory contract.
type IIAFactoryImplementationAuthorityDeployedIterator struct {
	Event *IIAFactoryImplementationAuthorityDeployed // Event containing the contract specifics and raw log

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
func (it *IIAFactoryImplementationAuthorityDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIAFactoryImplementationAuthorityDeployed)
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
		it.Event = new(IIAFactoryImplementationAuthorityDeployed)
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
func (it *IIAFactoryImplementationAuthorityDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIAFactoryImplementationAuthorityDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIAFactoryImplementationAuthorityDeployed represents a ImplementationAuthorityDeployed event raised by the IIAFactory contract.
type IIAFactoryImplementationAuthorityDeployed struct {
	Ia  common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterImplementationAuthorityDeployed is a free log retrieval operation binding the contract event 0x37ea3036943d4133847a61180abdc134103db7e6a69cf0c4e2dbbda8827b0d90.
//
// Solidity: event ImplementationAuthorityDeployed(address indexed _ia)
func (_IIAFactory *IIAFactoryFilterer) FilterImplementationAuthorityDeployed(opts *bind.FilterOpts, _ia []common.Address) (*IIAFactoryImplementationAuthorityDeployedIterator, error) {

	var _iaRule []interface{}
	for _, _iaItem := range _ia {
		_iaRule = append(_iaRule, _iaItem)
	}

	logs, sub, err := _IIAFactory.contract.FilterLogs(opts, "ImplementationAuthorityDeployed", _iaRule)
	if err != nil {
		return nil, err
	}
	return &IIAFactoryImplementationAuthorityDeployedIterator{contract: _IIAFactory.contract, event: "ImplementationAuthorityDeployed", logs: logs, sub: sub}, nil
}

// WatchImplementationAuthorityDeployed is a free log subscription operation binding the contract event 0x37ea3036943d4133847a61180abdc134103db7e6a69cf0c4e2dbbda8827b0d90.
//
// Solidity: event ImplementationAuthorityDeployed(address indexed _ia)
func (_IIAFactory *IIAFactoryFilterer) WatchImplementationAuthorityDeployed(opts *bind.WatchOpts, sink chan<- *IIAFactoryImplementationAuthorityDeployed, _ia []common.Address) (event.Subscription, error) {

	var _iaRule []interface{}
	for _, _iaItem := range _ia {
		_iaRule = append(_iaRule, _iaItem)
	}

	logs, sub, err := _IIAFactory.contract.WatchLogs(opts, "ImplementationAuthorityDeployed", _iaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIAFactoryImplementationAuthorityDeployed)
				if err := _IIAFactory.contract.UnpackLog(event, "ImplementationAuthorityDeployed", log); err != nil {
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

// ParseImplementationAuthorityDeployed is a log parse operation binding the contract event 0x37ea3036943d4133847a61180abdc134103db7e6a69cf0c4e2dbbda8827b0d90.
//
// Solidity: event ImplementationAuthorityDeployed(address indexed _ia)
func (_IIAFactory *IIAFactoryFilterer) ParseImplementationAuthorityDeployed(log types.Log) (*IIAFactoryImplementationAuthorityDeployed, error) {
	event := new(IIAFactoryImplementationAuthorityDeployed)
	if err := _IIAFactory.contract.UnpackLog(event, "ImplementationAuthorityDeployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
