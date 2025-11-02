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

// IModularComplianceMetaData contains all meta data concerning the IModularCompliance contract.
var IModularComplianceMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_module\",\"type\":\"address\"}],\"name\":\"ModuleAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"ModuleInteraction\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_module\",\"type\":\"address\"}],\"name\":\"ModuleRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenUnbound\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_module\",\"type\":\"address\"}],\"name\":\"addModule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"bindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"callData\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"_module\",\"type\":\"address\"}],\"name\":\"callModuleFunction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"canTransfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"created\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"destroyed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getModules\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenBound\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_module\",\"type\":\"address\"}],\"name\":\"isModuleBound\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_module\",\"type\":\"address\"}],\"name\":\"removeModule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferred\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"unbindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IModularComplianceABI is the input ABI used to generate the binding from.
// Deprecated: Use IModularComplianceMetaData.ABI instead.
var IModularComplianceABI = IModularComplianceMetaData.ABI

// IModularCompliance is an auto generated Go binding around an Ethereum contract.
type IModularCompliance struct {
	IModularComplianceCaller     // Read-only binding to the contract
	IModularComplianceTransactor // Write-only binding to the contract
	IModularComplianceFilterer   // Log filterer for contract events
}

// IModularComplianceCaller is an auto generated read-only Go binding around an Ethereum contract.
type IModularComplianceCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IModularComplianceTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IModularComplianceTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IModularComplianceFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IModularComplianceFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IModularComplianceSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IModularComplianceSession struct {
	Contract     *IModularCompliance // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// IModularComplianceCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IModularComplianceCallerSession struct {
	Contract *IModularComplianceCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// IModularComplianceTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IModularComplianceTransactorSession struct {
	Contract     *IModularComplianceTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// IModularComplianceRaw is an auto generated low-level Go binding around an Ethereum contract.
type IModularComplianceRaw struct {
	Contract *IModularCompliance // Generic contract binding to access the raw methods on
}

// IModularComplianceCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IModularComplianceCallerRaw struct {
	Contract *IModularComplianceCaller // Generic read-only contract binding to access the raw methods on
}

// IModularComplianceTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IModularComplianceTransactorRaw struct {
	Contract *IModularComplianceTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIModularCompliance creates a new instance of IModularCompliance, bound to a specific deployed contract.
func NewIModularCompliance(address common.Address, backend bind.ContractBackend) (*IModularCompliance, error) {
	contract, err := bindIModularCompliance(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IModularCompliance{IModularComplianceCaller: IModularComplianceCaller{contract: contract}, IModularComplianceTransactor: IModularComplianceTransactor{contract: contract}, IModularComplianceFilterer: IModularComplianceFilterer{contract: contract}}, nil
}

// NewIModularComplianceCaller creates a new read-only instance of IModularCompliance, bound to a specific deployed contract.
func NewIModularComplianceCaller(address common.Address, caller bind.ContractCaller) (*IModularComplianceCaller, error) {
	contract, err := bindIModularCompliance(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IModularComplianceCaller{contract: contract}, nil
}

// NewIModularComplianceTransactor creates a new write-only instance of IModularCompliance, bound to a specific deployed contract.
func NewIModularComplianceTransactor(address common.Address, transactor bind.ContractTransactor) (*IModularComplianceTransactor, error) {
	contract, err := bindIModularCompliance(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IModularComplianceTransactor{contract: contract}, nil
}

// NewIModularComplianceFilterer creates a new log filterer instance of IModularCompliance, bound to a specific deployed contract.
func NewIModularComplianceFilterer(address common.Address, filterer bind.ContractFilterer) (*IModularComplianceFilterer, error) {
	contract, err := bindIModularCompliance(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IModularComplianceFilterer{contract: contract}, nil
}

// bindIModularCompliance binds a generic wrapper to an already deployed contract.
func bindIModularCompliance(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IModularComplianceMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IModularCompliance *IModularComplianceRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IModularCompliance.Contract.IModularComplianceCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IModularCompliance *IModularComplianceRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IModularCompliance.Contract.IModularComplianceTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IModularCompliance *IModularComplianceRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IModularCompliance.Contract.IModularComplianceTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IModularCompliance *IModularComplianceCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IModularCompliance.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IModularCompliance *IModularComplianceTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IModularCompliance.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IModularCompliance *IModularComplianceTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IModularCompliance.Contract.contract.Transact(opts, method, params...)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_IModularCompliance *IModularComplianceCaller) CanTransfer(opts *bind.CallOpts, _from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	var out []interface{}
	err := _IModularCompliance.contract.Call(opts, &out, "canTransfer", _from, _to, _amount)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_IModularCompliance *IModularComplianceSession) CanTransfer(_from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	return _IModularCompliance.Contract.CanTransfer(&_IModularCompliance.CallOpts, _from, _to, _amount)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_IModularCompliance *IModularComplianceCallerSession) CanTransfer(_from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	return _IModularCompliance.Contract.CanTransfer(&_IModularCompliance.CallOpts, _from, _to, _amount)
}

// GetModules is a free data retrieval call binding the contract method 0xb2494df3.
//
// Solidity: function getModules() view returns(address[])
func (_IModularCompliance *IModularComplianceCaller) GetModules(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _IModularCompliance.contract.Call(opts, &out, "getModules")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetModules is a free data retrieval call binding the contract method 0xb2494df3.
//
// Solidity: function getModules() view returns(address[])
func (_IModularCompliance *IModularComplianceSession) GetModules() ([]common.Address, error) {
	return _IModularCompliance.Contract.GetModules(&_IModularCompliance.CallOpts)
}

// GetModules is a free data retrieval call binding the contract method 0xb2494df3.
//
// Solidity: function getModules() view returns(address[])
func (_IModularCompliance *IModularComplianceCallerSession) GetModules() ([]common.Address, error) {
	return _IModularCompliance.Contract.GetModules(&_IModularCompliance.CallOpts)
}

// GetTokenBound is a free data retrieval call binding the contract method 0x6a3edf28.
//
// Solidity: function getTokenBound() view returns(address)
func (_IModularCompliance *IModularComplianceCaller) GetTokenBound(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IModularCompliance.contract.Call(opts, &out, "getTokenBound")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTokenBound is a free data retrieval call binding the contract method 0x6a3edf28.
//
// Solidity: function getTokenBound() view returns(address)
func (_IModularCompliance *IModularComplianceSession) GetTokenBound() (common.Address, error) {
	return _IModularCompliance.Contract.GetTokenBound(&_IModularCompliance.CallOpts)
}

// GetTokenBound is a free data retrieval call binding the contract method 0x6a3edf28.
//
// Solidity: function getTokenBound() view returns(address)
func (_IModularCompliance *IModularComplianceCallerSession) GetTokenBound() (common.Address, error) {
	return _IModularCompliance.Contract.GetTokenBound(&_IModularCompliance.CallOpts)
}

// IsModuleBound is a free data retrieval call binding the contract method 0xa446d49f.
//
// Solidity: function isModuleBound(address _module) view returns(bool)
func (_IModularCompliance *IModularComplianceCaller) IsModuleBound(opts *bind.CallOpts, _module common.Address) (bool, error) {
	var out []interface{}
	err := _IModularCompliance.contract.Call(opts, &out, "isModuleBound", _module)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsModuleBound is a free data retrieval call binding the contract method 0xa446d49f.
//
// Solidity: function isModuleBound(address _module) view returns(bool)
func (_IModularCompliance *IModularComplianceSession) IsModuleBound(_module common.Address) (bool, error) {
	return _IModularCompliance.Contract.IsModuleBound(&_IModularCompliance.CallOpts, _module)
}

// IsModuleBound is a free data retrieval call binding the contract method 0xa446d49f.
//
// Solidity: function isModuleBound(address _module) view returns(bool)
func (_IModularCompliance *IModularComplianceCallerSession) IsModuleBound(_module common.Address) (bool, error) {
	return _IModularCompliance.Contract.IsModuleBound(&_IModularCompliance.CallOpts, _module)
}

// AddModule is a paid mutator transaction binding the contract method 0x1ed86f19.
//
// Solidity: function addModule(address _module) returns()
func (_IModularCompliance *IModularComplianceTransactor) AddModule(opts *bind.TransactOpts, _module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "addModule", _module)
}

// AddModule is a paid mutator transaction binding the contract method 0x1ed86f19.
//
// Solidity: function addModule(address _module) returns()
func (_IModularCompliance *IModularComplianceSession) AddModule(_module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.AddModule(&_IModularCompliance.TransactOpts, _module)
}

// AddModule is a paid mutator transaction binding the contract method 0x1ed86f19.
//
// Solidity: function addModule(address _module) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) AddModule(_module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.AddModule(&_IModularCompliance.TransactOpts, _module)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_IModularCompliance *IModularComplianceTransactor) BindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "bindToken", _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_IModularCompliance *IModularComplianceSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.BindToken(&_IModularCompliance.TransactOpts, _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.BindToken(&_IModularCompliance.TransactOpts, _token)
}

// CallModuleFunction is a paid mutator transaction binding the contract method 0xefb22d33.
//
// Solidity: function callModuleFunction(bytes callData, address _module) returns()
func (_IModularCompliance *IModularComplianceTransactor) CallModuleFunction(opts *bind.TransactOpts, callData []byte, _module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "callModuleFunction", callData, _module)
}

// CallModuleFunction is a paid mutator transaction binding the contract method 0xefb22d33.
//
// Solidity: function callModuleFunction(bytes callData, address _module) returns()
func (_IModularCompliance *IModularComplianceSession) CallModuleFunction(callData []byte, _module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.CallModuleFunction(&_IModularCompliance.TransactOpts, callData, _module)
}

// CallModuleFunction is a paid mutator transaction binding the contract method 0xefb22d33.
//
// Solidity: function callModuleFunction(bytes callData, address _module) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) CallModuleFunction(callData []byte, _module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.CallModuleFunction(&_IModularCompliance.TransactOpts, callData, _module)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceTransactor) Created(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "created", _to, _amount)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceSession) Created(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.Contract.Created(&_IModularCompliance.TransactOpts, _to, _amount)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) Created(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.Contract.Created(&_IModularCompliance.TransactOpts, _to, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceTransactor) Destroyed(opts *bind.TransactOpts, _from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "destroyed", _from, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceSession) Destroyed(_from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.Contract.Destroyed(&_IModularCompliance.TransactOpts, _from, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) Destroyed(_from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.Contract.Destroyed(&_IModularCompliance.TransactOpts, _from, _amount)
}

// RemoveModule is a paid mutator transaction binding the contract method 0xa0632461.
//
// Solidity: function removeModule(address _module) returns()
func (_IModularCompliance *IModularComplianceTransactor) RemoveModule(opts *bind.TransactOpts, _module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "removeModule", _module)
}

// RemoveModule is a paid mutator transaction binding the contract method 0xa0632461.
//
// Solidity: function removeModule(address _module) returns()
func (_IModularCompliance *IModularComplianceSession) RemoveModule(_module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.RemoveModule(&_IModularCompliance.TransactOpts, _module)
}

// RemoveModule is a paid mutator transaction binding the contract method 0xa0632461.
//
// Solidity: function removeModule(address _module) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) RemoveModule(_module common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.RemoveModule(&_IModularCompliance.TransactOpts, _module)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceTransactor) Transferred(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "transferred", _from, _to, _amount)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceSession) Transferred(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.Contract.Transferred(&_IModularCompliance.TransactOpts, _from, _to, _amount)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) Transferred(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IModularCompliance.Contract.Transferred(&_IModularCompliance.TransactOpts, _from, _to, _amount)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_IModularCompliance *IModularComplianceTransactor) UnbindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _IModularCompliance.contract.Transact(opts, "unbindToken", _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_IModularCompliance *IModularComplianceSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.UnbindToken(&_IModularCompliance.TransactOpts, _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_IModularCompliance *IModularComplianceTransactorSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _IModularCompliance.Contract.UnbindToken(&_IModularCompliance.TransactOpts, _token)
}

// IModularComplianceModuleAddedIterator is returned from FilterModuleAdded and is used to iterate over the raw logs and unpacked data for ModuleAdded events raised by the IModularCompliance contract.
type IModularComplianceModuleAddedIterator struct {
	Event *IModularComplianceModuleAdded // Event containing the contract specifics and raw log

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
func (it *IModularComplianceModuleAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IModularComplianceModuleAdded)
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
		it.Event = new(IModularComplianceModuleAdded)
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
func (it *IModularComplianceModuleAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IModularComplianceModuleAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IModularComplianceModuleAdded represents a ModuleAdded event raised by the IModularCompliance contract.
type IModularComplianceModuleAdded struct {
	Module common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterModuleAdded is a free log retrieval operation binding the contract event 0xead6a006345da1073a106d5f32372d2d2204f46cb0b4bca8f5ebafcbbed12b8a.
//
// Solidity: event ModuleAdded(address indexed _module)
func (_IModularCompliance *IModularComplianceFilterer) FilterModuleAdded(opts *bind.FilterOpts, _module []common.Address) (*IModularComplianceModuleAddedIterator, error) {

	var _moduleRule []interface{}
	for _, _moduleItem := range _module {
		_moduleRule = append(_moduleRule, _moduleItem)
	}

	logs, sub, err := _IModularCompliance.contract.FilterLogs(opts, "ModuleAdded", _moduleRule)
	if err != nil {
		return nil, err
	}
	return &IModularComplianceModuleAddedIterator{contract: _IModularCompliance.contract, event: "ModuleAdded", logs: logs, sub: sub}, nil
}

// WatchModuleAdded is a free log subscription operation binding the contract event 0xead6a006345da1073a106d5f32372d2d2204f46cb0b4bca8f5ebafcbbed12b8a.
//
// Solidity: event ModuleAdded(address indexed _module)
func (_IModularCompliance *IModularComplianceFilterer) WatchModuleAdded(opts *bind.WatchOpts, sink chan<- *IModularComplianceModuleAdded, _module []common.Address) (event.Subscription, error) {

	var _moduleRule []interface{}
	for _, _moduleItem := range _module {
		_moduleRule = append(_moduleRule, _moduleItem)
	}

	logs, sub, err := _IModularCompliance.contract.WatchLogs(opts, "ModuleAdded", _moduleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IModularComplianceModuleAdded)
				if err := _IModularCompliance.contract.UnpackLog(event, "ModuleAdded", log); err != nil {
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

// ParseModuleAdded is a log parse operation binding the contract event 0xead6a006345da1073a106d5f32372d2d2204f46cb0b4bca8f5ebafcbbed12b8a.
//
// Solidity: event ModuleAdded(address indexed _module)
func (_IModularCompliance *IModularComplianceFilterer) ParseModuleAdded(log types.Log) (*IModularComplianceModuleAdded, error) {
	event := new(IModularComplianceModuleAdded)
	if err := _IModularCompliance.contract.UnpackLog(event, "ModuleAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IModularComplianceModuleInteractionIterator is returned from FilterModuleInteraction and is used to iterate over the raw logs and unpacked data for ModuleInteraction events raised by the IModularCompliance contract.
type IModularComplianceModuleInteractionIterator struct {
	Event *IModularComplianceModuleInteraction // Event containing the contract specifics and raw log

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
func (it *IModularComplianceModuleInteractionIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IModularComplianceModuleInteraction)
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
		it.Event = new(IModularComplianceModuleInteraction)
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
func (it *IModularComplianceModuleInteractionIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IModularComplianceModuleInteractionIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IModularComplianceModuleInteraction represents a ModuleInteraction event raised by the IModularCompliance contract.
type IModularComplianceModuleInteraction struct {
	Target   common.Address
	Selector [4]byte
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterModuleInteraction is a free log retrieval operation binding the contract event 0x20d79de70adcc6e9353d8a9a5646b46dc352710d0a310b1ad1f67faeca7ef891.
//
// Solidity: event ModuleInteraction(address indexed target, bytes4 selector)
func (_IModularCompliance *IModularComplianceFilterer) FilterModuleInteraction(opts *bind.FilterOpts, target []common.Address) (*IModularComplianceModuleInteractionIterator, error) {

	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _IModularCompliance.contract.FilterLogs(opts, "ModuleInteraction", targetRule)
	if err != nil {
		return nil, err
	}
	return &IModularComplianceModuleInteractionIterator{contract: _IModularCompliance.contract, event: "ModuleInteraction", logs: logs, sub: sub}, nil
}

// WatchModuleInteraction is a free log subscription operation binding the contract event 0x20d79de70adcc6e9353d8a9a5646b46dc352710d0a310b1ad1f67faeca7ef891.
//
// Solidity: event ModuleInteraction(address indexed target, bytes4 selector)
func (_IModularCompliance *IModularComplianceFilterer) WatchModuleInteraction(opts *bind.WatchOpts, sink chan<- *IModularComplianceModuleInteraction, target []common.Address) (event.Subscription, error) {

	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _IModularCompliance.contract.WatchLogs(opts, "ModuleInteraction", targetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IModularComplianceModuleInteraction)
				if err := _IModularCompliance.contract.UnpackLog(event, "ModuleInteraction", log); err != nil {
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

// ParseModuleInteraction is a log parse operation binding the contract event 0x20d79de70adcc6e9353d8a9a5646b46dc352710d0a310b1ad1f67faeca7ef891.
//
// Solidity: event ModuleInteraction(address indexed target, bytes4 selector)
func (_IModularCompliance *IModularComplianceFilterer) ParseModuleInteraction(log types.Log) (*IModularComplianceModuleInteraction, error) {
	event := new(IModularComplianceModuleInteraction)
	if err := _IModularCompliance.contract.UnpackLog(event, "ModuleInteraction", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IModularComplianceModuleRemovedIterator is returned from FilterModuleRemoved and is used to iterate over the raw logs and unpacked data for ModuleRemoved events raised by the IModularCompliance contract.
type IModularComplianceModuleRemovedIterator struct {
	Event *IModularComplianceModuleRemoved // Event containing the contract specifics and raw log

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
func (it *IModularComplianceModuleRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IModularComplianceModuleRemoved)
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
		it.Event = new(IModularComplianceModuleRemoved)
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
func (it *IModularComplianceModuleRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IModularComplianceModuleRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IModularComplianceModuleRemoved represents a ModuleRemoved event raised by the IModularCompliance contract.
type IModularComplianceModuleRemoved struct {
	Module common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterModuleRemoved is a free log retrieval operation binding the contract event 0x0a1ee69f55c33d8467c69ca59ce2007a737a88603d75392972520bf67cb513b8.
//
// Solidity: event ModuleRemoved(address indexed _module)
func (_IModularCompliance *IModularComplianceFilterer) FilterModuleRemoved(opts *bind.FilterOpts, _module []common.Address) (*IModularComplianceModuleRemovedIterator, error) {

	var _moduleRule []interface{}
	for _, _moduleItem := range _module {
		_moduleRule = append(_moduleRule, _moduleItem)
	}

	logs, sub, err := _IModularCompliance.contract.FilterLogs(opts, "ModuleRemoved", _moduleRule)
	if err != nil {
		return nil, err
	}
	return &IModularComplianceModuleRemovedIterator{contract: _IModularCompliance.contract, event: "ModuleRemoved", logs: logs, sub: sub}, nil
}

// WatchModuleRemoved is a free log subscription operation binding the contract event 0x0a1ee69f55c33d8467c69ca59ce2007a737a88603d75392972520bf67cb513b8.
//
// Solidity: event ModuleRemoved(address indexed _module)
func (_IModularCompliance *IModularComplianceFilterer) WatchModuleRemoved(opts *bind.WatchOpts, sink chan<- *IModularComplianceModuleRemoved, _module []common.Address) (event.Subscription, error) {

	var _moduleRule []interface{}
	for _, _moduleItem := range _module {
		_moduleRule = append(_moduleRule, _moduleItem)
	}

	logs, sub, err := _IModularCompliance.contract.WatchLogs(opts, "ModuleRemoved", _moduleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IModularComplianceModuleRemoved)
				if err := _IModularCompliance.contract.UnpackLog(event, "ModuleRemoved", log); err != nil {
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

// ParseModuleRemoved is a log parse operation binding the contract event 0x0a1ee69f55c33d8467c69ca59ce2007a737a88603d75392972520bf67cb513b8.
//
// Solidity: event ModuleRemoved(address indexed _module)
func (_IModularCompliance *IModularComplianceFilterer) ParseModuleRemoved(log types.Log) (*IModularComplianceModuleRemoved, error) {
	event := new(IModularComplianceModuleRemoved)
	if err := _IModularCompliance.contract.UnpackLog(event, "ModuleRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IModularComplianceTokenBoundIterator is returned from FilterTokenBound and is used to iterate over the raw logs and unpacked data for TokenBound events raised by the IModularCompliance contract.
type IModularComplianceTokenBoundIterator struct {
	Event *IModularComplianceTokenBound // Event containing the contract specifics and raw log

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
func (it *IModularComplianceTokenBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IModularComplianceTokenBound)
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
		it.Event = new(IModularComplianceTokenBound)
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
func (it *IModularComplianceTokenBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IModularComplianceTokenBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IModularComplianceTokenBound represents a TokenBound event raised by the IModularCompliance contract.
type IModularComplianceTokenBound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenBound is a free log retrieval operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_IModularCompliance *IModularComplianceFilterer) FilterTokenBound(opts *bind.FilterOpts) (*IModularComplianceTokenBoundIterator, error) {

	logs, sub, err := _IModularCompliance.contract.FilterLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return &IModularComplianceTokenBoundIterator{contract: _IModularCompliance.contract, event: "TokenBound", logs: logs, sub: sub}, nil
}

// WatchTokenBound is a free log subscription operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_IModularCompliance *IModularComplianceFilterer) WatchTokenBound(opts *bind.WatchOpts, sink chan<- *IModularComplianceTokenBound) (event.Subscription, error) {

	logs, sub, err := _IModularCompliance.contract.WatchLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IModularComplianceTokenBound)
				if err := _IModularCompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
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
func (_IModularCompliance *IModularComplianceFilterer) ParseTokenBound(log types.Log) (*IModularComplianceTokenBound, error) {
	event := new(IModularComplianceTokenBound)
	if err := _IModularCompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IModularComplianceTokenUnboundIterator is returned from FilterTokenUnbound and is used to iterate over the raw logs and unpacked data for TokenUnbound events raised by the IModularCompliance contract.
type IModularComplianceTokenUnboundIterator struct {
	Event *IModularComplianceTokenUnbound // Event containing the contract specifics and raw log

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
func (it *IModularComplianceTokenUnboundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IModularComplianceTokenUnbound)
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
		it.Event = new(IModularComplianceTokenUnbound)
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
func (it *IModularComplianceTokenUnboundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IModularComplianceTokenUnboundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IModularComplianceTokenUnbound represents a TokenUnbound event raised by the IModularCompliance contract.
type IModularComplianceTokenUnbound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenUnbound is a free log retrieval operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_IModularCompliance *IModularComplianceFilterer) FilterTokenUnbound(opts *bind.FilterOpts) (*IModularComplianceTokenUnboundIterator, error) {

	logs, sub, err := _IModularCompliance.contract.FilterLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return &IModularComplianceTokenUnboundIterator{contract: _IModularCompliance.contract, event: "TokenUnbound", logs: logs, sub: sub}, nil
}

// WatchTokenUnbound is a free log subscription operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_IModularCompliance *IModularComplianceFilterer) WatchTokenUnbound(opts *bind.WatchOpts, sink chan<- *IModularComplianceTokenUnbound) (event.Subscription, error) {

	logs, sub, err := _IModularCompliance.contract.WatchLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IModularComplianceTokenUnbound)
				if err := _IModularCompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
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
func (_IModularCompliance *IModularComplianceFilterer) ParseTokenUnbound(log types.Log) (*IModularComplianceTokenUnbound, error) {
	event := new(IModularComplianceTokenUnbound)
	if err := _IModularCompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
