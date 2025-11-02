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

// IModuleMetaData contains all meta data concerning the IModule contract.
var IModuleMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"ComplianceBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"ComplianceUnbound\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"bindCompliance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"canComplianceBind\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"isComplianceBound\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isPlugAndPlay\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"moduleBurnAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"moduleCheck\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"moduleMintAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"moduleTransferAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"unbindCompliance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IModuleABI is the input ABI used to generate the binding from.
// Deprecated: Use IModuleMetaData.ABI instead.
var IModuleABI = IModuleMetaData.ABI

// IModule is an auto generated Go binding around an Ethereum contract.
type IModule struct {
	IModuleCaller     // Read-only binding to the contract
	IModuleTransactor // Write-only binding to the contract
	IModuleFilterer   // Log filterer for contract events
}

// IModuleCaller is an auto generated read-only Go binding around an Ethereum contract.
type IModuleCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IModuleTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IModuleTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IModuleFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IModuleFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IModuleSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IModuleSession struct {
	Contract     *IModule          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IModuleCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IModuleCallerSession struct {
	Contract *IModuleCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// IModuleTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IModuleTransactorSession struct {
	Contract     *IModuleTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// IModuleRaw is an auto generated low-level Go binding around an Ethereum contract.
type IModuleRaw struct {
	Contract *IModule // Generic contract binding to access the raw methods on
}

// IModuleCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IModuleCallerRaw struct {
	Contract *IModuleCaller // Generic read-only contract binding to access the raw methods on
}

// IModuleTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IModuleTransactorRaw struct {
	Contract *IModuleTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIModule creates a new instance of IModule, bound to a specific deployed contract.
func NewIModule(address common.Address, backend bind.ContractBackend) (*IModule, error) {
	contract, err := bindIModule(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IModule{IModuleCaller: IModuleCaller{contract: contract}, IModuleTransactor: IModuleTransactor{contract: contract}, IModuleFilterer: IModuleFilterer{contract: contract}}, nil
}

// NewIModuleCaller creates a new read-only instance of IModule, bound to a specific deployed contract.
func NewIModuleCaller(address common.Address, caller bind.ContractCaller) (*IModuleCaller, error) {
	contract, err := bindIModule(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IModuleCaller{contract: contract}, nil
}

// NewIModuleTransactor creates a new write-only instance of IModule, bound to a specific deployed contract.
func NewIModuleTransactor(address common.Address, transactor bind.ContractTransactor) (*IModuleTransactor, error) {
	contract, err := bindIModule(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IModuleTransactor{contract: contract}, nil
}

// NewIModuleFilterer creates a new log filterer instance of IModule, bound to a specific deployed contract.
func NewIModuleFilterer(address common.Address, filterer bind.ContractFilterer) (*IModuleFilterer, error) {
	contract, err := bindIModule(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IModuleFilterer{contract: contract}, nil
}

// bindIModule binds a generic wrapper to an already deployed contract.
func bindIModule(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IModuleMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IModule *IModuleRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IModule.Contract.IModuleCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IModule *IModuleRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IModule.Contract.IModuleTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IModule *IModuleRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IModule.Contract.IModuleTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IModule *IModuleCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IModule.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IModule *IModuleTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IModule.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IModule *IModuleTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IModule.Contract.contract.Transact(opts, method, params...)
}

// CanComplianceBind is a free data retrieval call binding the contract method 0xbcc21053.
//
// Solidity: function canComplianceBind(address _compliance) view returns(bool)
func (_IModule *IModuleCaller) CanComplianceBind(opts *bind.CallOpts, _compliance common.Address) (bool, error) {
	var out []interface{}
	err := _IModule.contract.Call(opts, &out, "canComplianceBind", _compliance)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanComplianceBind is a free data retrieval call binding the contract method 0xbcc21053.
//
// Solidity: function canComplianceBind(address _compliance) view returns(bool)
func (_IModule *IModuleSession) CanComplianceBind(_compliance common.Address) (bool, error) {
	return _IModule.Contract.CanComplianceBind(&_IModule.CallOpts, _compliance)
}

// CanComplianceBind is a free data retrieval call binding the contract method 0xbcc21053.
//
// Solidity: function canComplianceBind(address _compliance) view returns(bool)
func (_IModule *IModuleCallerSession) CanComplianceBind(_compliance common.Address) (bool, error) {
	return _IModule.Contract.CanComplianceBind(&_IModule.CallOpts, _compliance)
}

// IsComplianceBound is a free data retrieval call binding the contract method 0x4cf4d295.
//
// Solidity: function isComplianceBound(address _compliance) view returns(bool)
func (_IModule *IModuleCaller) IsComplianceBound(opts *bind.CallOpts, _compliance common.Address) (bool, error) {
	var out []interface{}
	err := _IModule.contract.Call(opts, &out, "isComplianceBound", _compliance)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsComplianceBound is a free data retrieval call binding the contract method 0x4cf4d295.
//
// Solidity: function isComplianceBound(address _compliance) view returns(bool)
func (_IModule *IModuleSession) IsComplianceBound(_compliance common.Address) (bool, error) {
	return _IModule.Contract.IsComplianceBound(&_IModule.CallOpts, _compliance)
}

// IsComplianceBound is a free data retrieval call binding the contract method 0x4cf4d295.
//
// Solidity: function isComplianceBound(address _compliance) view returns(bool)
func (_IModule *IModuleCallerSession) IsComplianceBound(_compliance common.Address) (bool, error) {
	return _IModule.Contract.IsComplianceBound(&_IModule.CallOpts, _compliance)
}

// IsPlugAndPlay is a free data retrieval call binding the contract method 0xe6f5e807.
//
// Solidity: function isPlugAndPlay() pure returns(bool)
func (_IModule *IModuleCaller) IsPlugAndPlay(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _IModule.contract.Call(opts, &out, "isPlugAndPlay")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPlugAndPlay is a free data retrieval call binding the contract method 0xe6f5e807.
//
// Solidity: function isPlugAndPlay() pure returns(bool)
func (_IModule *IModuleSession) IsPlugAndPlay() (bool, error) {
	return _IModule.Contract.IsPlugAndPlay(&_IModule.CallOpts)
}

// IsPlugAndPlay is a free data retrieval call binding the contract method 0xe6f5e807.
//
// Solidity: function isPlugAndPlay() pure returns(bool)
func (_IModule *IModuleCallerSession) IsPlugAndPlay() (bool, error) {
	return _IModule.Contract.IsPlugAndPlay(&_IModule.CallOpts)
}

// ModuleCheck is a free data retrieval call binding the contract method 0x013b7ce4.
//
// Solidity: function moduleCheck(address _from, address _to, uint256 _value, address _compliance) view returns(bool)
func (_IModule *IModuleCaller) ModuleCheck(opts *bind.CallOpts, _from common.Address, _to common.Address, _value *big.Int, _compliance common.Address) (bool, error) {
	var out []interface{}
	err := _IModule.contract.Call(opts, &out, "moduleCheck", _from, _to, _value, _compliance)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ModuleCheck is a free data retrieval call binding the contract method 0x013b7ce4.
//
// Solidity: function moduleCheck(address _from, address _to, uint256 _value, address _compliance) view returns(bool)
func (_IModule *IModuleSession) ModuleCheck(_from common.Address, _to common.Address, _value *big.Int, _compliance common.Address) (bool, error) {
	return _IModule.Contract.ModuleCheck(&_IModule.CallOpts, _from, _to, _value, _compliance)
}

// ModuleCheck is a free data retrieval call binding the contract method 0x013b7ce4.
//
// Solidity: function moduleCheck(address _from, address _to, uint256 _value, address _compliance) view returns(bool)
func (_IModule *IModuleCallerSession) ModuleCheck(_from common.Address, _to common.Address, _value *big.Int, _compliance common.Address) (bool, error) {
	return _IModule.Contract.ModuleCheck(&_IModule.CallOpts, _from, _to, _value, _compliance)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string _name)
func (_IModule *IModuleCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _IModule.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string _name)
func (_IModule *IModuleSession) Name() (string, error) {
	return _IModule.Contract.Name(&_IModule.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string _name)
func (_IModule *IModuleCallerSession) Name() (string, error) {
	return _IModule.Contract.Name(&_IModule.CallOpts)
}

// BindCompliance is a paid mutator transaction binding the contract method 0x4a932544.
//
// Solidity: function bindCompliance(address _compliance) returns()
func (_IModule *IModuleTransactor) BindCompliance(opts *bind.TransactOpts, _compliance common.Address) (*types.Transaction, error) {
	return _IModule.contract.Transact(opts, "bindCompliance", _compliance)
}

// BindCompliance is a paid mutator transaction binding the contract method 0x4a932544.
//
// Solidity: function bindCompliance(address _compliance) returns()
func (_IModule *IModuleSession) BindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _IModule.Contract.BindCompliance(&_IModule.TransactOpts, _compliance)
}

// BindCompliance is a paid mutator transaction binding the contract method 0x4a932544.
//
// Solidity: function bindCompliance(address _compliance) returns()
func (_IModule *IModuleTransactorSession) BindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _IModule.Contract.BindCompliance(&_IModule.TransactOpts, _compliance)
}

// ModuleBurnAction is a paid mutator transaction binding the contract method 0x372491a2.
//
// Solidity: function moduleBurnAction(address _from, uint256 _value) returns()
func (_IModule *IModuleTransactor) ModuleBurnAction(opts *bind.TransactOpts, _from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.contract.Transact(opts, "moduleBurnAction", _from, _value)
}

// ModuleBurnAction is a paid mutator transaction binding the contract method 0x372491a2.
//
// Solidity: function moduleBurnAction(address _from, uint256 _value) returns()
func (_IModule *IModuleSession) ModuleBurnAction(_from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.Contract.ModuleBurnAction(&_IModule.TransactOpts, _from, _value)
}

// ModuleBurnAction is a paid mutator transaction binding the contract method 0x372491a2.
//
// Solidity: function moduleBurnAction(address _from, uint256 _value) returns()
func (_IModule *IModuleTransactorSession) ModuleBurnAction(_from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.Contract.ModuleBurnAction(&_IModule.TransactOpts, _from, _value)
}

// ModuleMintAction is a paid mutator transaction binding the contract method 0xf104a8c9.
//
// Solidity: function moduleMintAction(address _to, uint256 _value) returns()
func (_IModule *IModuleTransactor) ModuleMintAction(opts *bind.TransactOpts, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.contract.Transact(opts, "moduleMintAction", _to, _value)
}

// ModuleMintAction is a paid mutator transaction binding the contract method 0xf104a8c9.
//
// Solidity: function moduleMintAction(address _to, uint256 _value) returns()
func (_IModule *IModuleSession) ModuleMintAction(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.Contract.ModuleMintAction(&_IModule.TransactOpts, _to, _value)
}

// ModuleMintAction is a paid mutator transaction binding the contract method 0xf104a8c9.
//
// Solidity: function moduleMintAction(address _to, uint256 _value) returns()
func (_IModule *IModuleTransactorSession) ModuleMintAction(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.Contract.ModuleMintAction(&_IModule.TransactOpts, _to, _value)
}

// ModuleTransferAction is a paid mutator transaction binding the contract method 0x2cb7e1ec.
//
// Solidity: function moduleTransferAction(address _from, address _to, uint256 _value) returns()
func (_IModule *IModuleTransactor) ModuleTransferAction(opts *bind.TransactOpts, _from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.contract.Transact(opts, "moduleTransferAction", _from, _to, _value)
}

// ModuleTransferAction is a paid mutator transaction binding the contract method 0x2cb7e1ec.
//
// Solidity: function moduleTransferAction(address _from, address _to, uint256 _value) returns()
func (_IModule *IModuleSession) ModuleTransferAction(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.Contract.ModuleTransferAction(&_IModule.TransactOpts, _from, _to, _value)
}

// ModuleTransferAction is a paid mutator transaction binding the contract method 0x2cb7e1ec.
//
// Solidity: function moduleTransferAction(address _from, address _to, uint256 _value) returns()
func (_IModule *IModuleTransactorSession) ModuleTransferAction(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _IModule.Contract.ModuleTransferAction(&_IModule.TransactOpts, _from, _to, _value)
}

// UnbindCompliance is a paid mutator transaction binding the contract method 0x0694a5fb.
//
// Solidity: function unbindCompliance(address _compliance) returns()
func (_IModule *IModuleTransactor) UnbindCompliance(opts *bind.TransactOpts, _compliance common.Address) (*types.Transaction, error) {
	return _IModule.contract.Transact(opts, "unbindCompliance", _compliance)
}

// UnbindCompliance is a paid mutator transaction binding the contract method 0x0694a5fb.
//
// Solidity: function unbindCompliance(address _compliance) returns()
func (_IModule *IModuleSession) UnbindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _IModule.Contract.UnbindCompliance(&_IModule.TransactOpts, _compliance)
}

// UnbindCompliance is a paid mutator transaction binding the contract method 0x0694a5fb.
//
// Solidity: function unbindCompliance(address _compliance) returns()
func (_IModule *IModuleTransactorSession) UnbindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _IModule.Contract.UnbindCompliance(&_IModule.TransactOpts, _compliance)
}

// IModuleComplianceBoundIterator is returned from FilterComplianceBound and is used to iterate over the raw logs and unpacked data for ComplianceBound events raised by the IModule contract.
type IModuleComplianceBoundIterator struct {
	Event *IModuleComplianceBound // Event containing the contract specifics and raw log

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
func (it *IModuleComplianceBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IModuleComplianceBound)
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
		it.Event = new(IModuleComplianceBound)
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
func (it *IModuleComplianceBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IModuleComplianceBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IModuleComplianceBound represents a ComplianceBound event raised by the IModule contract.
type IModuleComplianceBound struct {
	Compliance common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterComplianceBound is a free log retrieval operation binding the contract event 0x1f7b76c58fb697eb53c6c7c1becb96911516a136e24d7ced386b2355358b75a3.
//
// Solidity: event ComplianceBound(address indexed _compliance)
func (_IModule *IModuleFilterer) FilterComplianceBound(opts *bind.FilterOpts, _compliance []common.Address) (*IModuleComplianceBoundIterator, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _IModule.contract.FilterLogs(opts, "ComplianceBound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return &IModuleComplianceBoundIterator{contract: _IModule.contract, event: "ComplianceBound", logs: logs, sub: sub}, nil
}

// WatchComplianceBound is a free log subscription operation binding the contract event 0x1f7b76c58fb697eb53c6c7c1becb96911516a136e24d7ced386b2355358b75a3.
//
// Solidity: event ComplianceBound(address indexed _compliance)
func (_IModule *IModuleFilterer) WatchComplianceBound(opts *bind.WatchOpts, sink chan<- *IModuleComplianceBound, _compliance []common.Address) (event.Subscription, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _IModule.contract.WatchLogs(opts, "ComplianceBound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IModuleComplianceBound)
				if err := _IModule.contract.UnpackLog(event, "ComplianceBound", log); err != nil {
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

// ParseComplianceBound is a log parse operation binding the contract event 0x1f7b76c58fb697eb53c6c7c1becb96911516a136e24d7ced386b2355358b75a3.
//
// Solidity: event ComplianceBound(address indexed _compliance)
func (_IModule *IModuleFilterer) ParseComplianceBound(log types.Log) (*IModuleComplianceBound, error) {
	event := new(IModuleComplianceBound)
	if err := _IModule.contract.UnpackLog(event, "ComplianceBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IModuleComplianceUnboundIterator is returned from FilterComplianceUnbound and is used to iterate over the raw logs and unpacked data for ComplianceUnbound events raised by the IModule contract.
type IModuleComplianceUnboundIterator struct {
	Event *IModuleComplianceUnbound // Event containing the contract specifics and raw log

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
func (it *IModuleComplianceUnboundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IModuleComplianceUnbound)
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
		it.Event = new(IModuleComplianceUnbound)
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
func (it *IModuleComplianceUnboundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IModuleComplianceUnboundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IModuleComplianceUnbound represents a ComplianceUnbound event raised by the IModule contract.
type IModuleComplianceUnbound struct {
	Compliance common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterComplianceUnbound is a free log retrieval operation binding the contract event 0x408b49d9be1c914c52a0227e18a077e5a892dddf32a26cfa94a5d9708fad7718.
//
// Solidity: event ComplianceUnbound(address indexed _compliance)
func (_IModule *IModuleFilterer) FilterComplianceUnbound(opts *bind.FilterOpts, _compliance []common.Address) (*IModuleComplianceUnboundIterator, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _IModule.contract.FilterLogs(opts, "ComplianceUnbound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return &IModuleComplianceUnboundIterator{contract: _IModule.contract, event: "ComplianceUnbound", logs: logs, sub: sub}, nil
}

// WatchComplianceUnbound is a free log subscription operation binding the contract event 0x408b49d9be1c914c52a0227e18a077e5a892dddf32a26cfa94a5d9708fad7718.
//
// Solidity: event ComplianceUnbound(address indexed _compliance)
func (_IModule *IModuleFilterer) WatchComplianceUnbound(opts *bind.WatchOpts, sink chan<- *IModuleComplianceUnbound, _compliance []common.Address) (event.Subscription, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _IModule.contract.WatchLogs(opts, "ComplianceUnbound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IModuleComplianceUnbound)
				if err := _IModule.contract.UnpackLog(event, "ComplianceUnbound", log); err != nil {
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

// ParseComplianceUnbound is a log parse operation binding the contract event 0x408b49d9be1c914c52a0227e18a077e5a892dddf32a26cfa94a5d9708fad7718.
//
// Solidity: event ComplianceUnbound(address indexed _compliance)
func (_IModule *IModuleFilterer) ParseComplianceUnbound(log types.Log) (*IModuleComplianceUnbound, error) {
	event := new(IModuleComplianceUnbound)
	if err := _IModule.contract.UnpackLog(event, "ComplianceUnbound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
