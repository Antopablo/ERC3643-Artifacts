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

// AbstractModuleUpgradeableMetaData contains all meta data concerning the AbstractModuleUpgradeable contract.
var AbstractModuleUpgradeableMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"previousAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"AdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"beacon\",\"type\":\"address\"}],\"name\":\"BeaconUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"ComplianceBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"ComplianceUnbound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"bindCompliance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"canComplianceBind\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"isComplianceBound\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isPlugAndPlay\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"moduleBurnAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"moduleCheck\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"moduleMintAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"moduleTransferAction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"unbindCompliance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"}],\"name\":\"upgradeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
}

// AbstractModuleUpgradeableABI is the input ABI used to generate the binding from.
// Deprecated: Use AbstractModuleUpgradeableMetaData.ABI instead.
var AbstractModuleUpgradeableABI = AbstractModuleUpgradeableMetaData.ABI

// AbstractModuleUpgradeable is an auto generated Go binding around an Ethereum contract.
type AbstractModuleUpgradeable struct {
	AbstractModuleUpgradeableCaller     // Read-only binding to the contract
	AbstractModuleUpgradeableTransactor // Write-only binding to the contract
	AbstractModuleUpgradeableFilterer   // Log filterer for contract events
}

// AbstractModuleUpgradeableCaller is an auto generated read-only Go binding around an Ethereum contract.
type AbstractModuleUpgradeableCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbstractModuleUpgradeableTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AbstractModuleUpgradeableTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbstractModuleUpgradeableFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AbstractModuleUpgradeableFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbstractModuleUpgradeableSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AbstractModuleUpgradeableSession struct {
	Contract     *AbstractModuleUpgradeable // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// AbstractModuleUpgradeableCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AbstractModuleUpgradeableCallerSession struct {
	Contract *AbstractModuleUpgradeableCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// AbstractModuleUpgradeableTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AbstractModuleUpgradeableTransactorSession struct {
	Contract     *AbstractModuleUpgradeableTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// AbstractModuleUpgradeableRaw is an auto generated low-level Go binding around an Ethereum contract.
type AbstractModuleUpgradeableRaw struct {
	Contract *AbstractModuleUpgradeable // Generic contract binding to access the raw methods on
}

// AbstractModuleUpgradeableCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AbstractModuleUpgradeableCallerRaw struct {
	Contract *AbstractModuleUpgradeableCaller // Generic read-only contract binding to access the raw methods on
}

// AbstractModuleUpgradeableTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AbstractModuleUpgradeableTransactorRaw struct {
	Contract *AbstractModuleUpgradeableTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAbstractModuleUpgradeable creates a new instance of AbstractModuleUpgradeable, bound to a specific deployed contract.
func NewAbstractModuleUpgradeable(address common.Address, backend bind.ContractBackend) (*AbstractModuleUpgradeable, error) {
	contract, err := bindAbstractModuleUpgradeable(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeable{AbstractModuleUpgradeableCaller: AbstractModuleUpgradeableCaller{contract: contract}, AbstractModuleUpgradeableTransactor: AbstractModuleUpgradeableTransactor{contract: contract}, AbstractModuleUpgradeableFilterer: AbstractModuleUpgradeableFilterer{contract: contract}}, nil
}

// NewAbstractModuleUpgradeableCaller creates a new read-only instance of AbstractModuleUpgradeable, bound to a specific deployed contract.
func NewAbstractModuleUpgradeableCaller(address common.Address, caller bind.ContractCaller) (*AbstractModuleUpgradeableCaller, error) {
	contract, err := bindAbstractModuleUpgradeable(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableCaller{contract: contract}, nil
}

// NewAbstractModuleUpgradeableTransactor creates a new write-only instance of AbstractModuleUpgradeable, bound to a specific deployed contract.
func NewAbstractModuleUpgradeableTransactor(address common.Address, transactor bind.ContractTransactor) (*AbstractModuleUpgradeableTransactor, error) {
	contract, err := bindAbstractModuleUpgradeable(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableTransactor{contract: contract}, nil
}

// NewAbstractModuleUpgradeableFilterer creates a new log filterer instance of AbstractModuleUpgradeable, bound to a specific deployed contract.
func NewAbstractModuleUpgradeableFilterer(address common.Address, filterer bind.ContractFilterer) (*AbstractModuleUpgradeableFilterer, error) {
	contract, err := bindAbstractModuleUpgradeable(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableFilterer{contract: contract}, nil
}

// bindAbstractModuleUpgradeable binds a generic wrapper to an already deployed contract.
func bindAbstractModuleUpgradeable(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AbstractModuleUpgradeableMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbstractModuleUpgradeable.Contract.AbstractModuleUpgradeableCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.AbstractModuleUpgradeableTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.AbstractModuleUpgradeableTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbstractModuleUpgradeable.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.contract.Transact(opts, method, params...)
}

// CanComplianceBind is a free data retrieval call binding the contract method 0xbcc21053.
//
// Solidity: function canComplianceBind(address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCaller) CanComplianceBind(opts *bind.CallOpts, _compliance common.Address) (bool, error) {
	var out []interface{}
	err := _AbstractModuleUpgradeable.contract.Call(opts, &out, "canComplianceBind", _compliance)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanComplianceBind is a free data retrieval call binding the contract method 0xbcc21053.
//
// Solidity: function canComplianceBind(address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) CanComplianceBind(_compliance common.Address) (bool, error) {
	return _AbstractModuleUpgradeable.Contract.CanComplianceBind(&_AbstractModuleUpgradeable.CallOpts, _compliance)
}

// CanComplianceBind is a free data retrieval call binding the contract method 0xbcc21053.
//
// Solidity: function canComplianceBind(address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerSession) CanComplianceBind(_compliance common.Address) (bool, error) {
	return _AbstractModuleUpgradeable.Contract.CanComplianceBind(&_AbstractModuleUpgradeable.CallOpts, _compliance)
}

// IsComplianceBound is a free data retrieval call binding the contract method 0x4cf4d295.
//
// Solidity: function isComplianceBound(address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCaller) IsComplianceBound(opts *bind.CallOpts, _compliance common.Address) (bool, error) {
	var out []interface{}
	err := _AbstractModuleUpgradeable.contract.Call(opts, &out, "isComplianceBound", _compliance)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsComplianceBound is a free data retrieval call binding the contract method 0x4cf4d295.
//
// Solidity: function isComplianceBound(address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) IsComplianceBound(_compliance common.Address) (bool, error) {
	return _AbstractModuleUpgradeable.Contract.IsComplianceBound(&_AbstractModuleUpgradeable.CallOpts, _compliance)
}

// IsComplianceBound is a free data retrieval call binding the contract method 0x4cf4d295.
//
// Solidity: function isComplianceBound(address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerSession) IsComplianceBound(_compliance common.Address) (bool, error) {
	return _AbstractModuleUpgradeable.Contract.IsComplianceBound(&_AbstractModuleUpgradeable.CallOpts, _compliance)
}

// IsPlugAndPlay is a free data retrieval call binding the contract method 0xe6f5e807.
//
// Solidity: function isPlugAndPlay() pure returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCaller) IsPlugAndPlay(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AbstractModuleUpgradeable.contract.Call(opts, &out, "isPlugAndPlay")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPlugAndPlay is a free data retrieval call binding the contract method 0xe6f5e807.
//
// Solidity: function isPlugAndPlay() pure returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) IsPlugAndPlay() (bool, error) {
	return _AbstractModuleUpgradeable.Contract.IsPlugAndPlay(&_AbstractModuleUpgradeable.CallOpts)
}

// IsPlugAndPlay is a free data retrieval call binding the contract method 0xe6f5e807.
//
// Solidity: function isPlugAndPlay() pure returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerSession) IsPlugAndPlay() (bool, error) {
	return _AbstractModuleUpgradeable.Contract.IsPlugAndPlay(&_AbstractModuleUpgradeable.CallOpts)
}

// ModuleCheck is a free data retrieval call binding the contract method 0x013b7ce4.
//
// Solidity: function moduleCheck(address _from, address _to, uint256 _value, address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCaller) ModuleCheck(opts *bind.CallOpts, _from common.Address, _to common.Address, _value *big.Int, _compliance common.Address) (bool, error) {
	var out []interface{}
	err := _AbstractModuleUpgradeable.contract.Call(opts, &out, "moduleCheck", _from, _to, _value, _compliance)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ModuleCheck is a free data retrieval call binding the contract method 0x013b7ce4.
//
// Solidity: function moduleCheck(address _from, address _to, uint256 _value, address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) ModuleCheck(_from common.Address, _to common.Address, _value *big.Int, _compliance common.Address) (bool, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleCheck(&_AbstractModuleUpgradeable.CallOpts, _from, _to, _value, _compliance)
}

// ModuleCheck is a free data retrieval call binding the contract method 0x013b7ce4.
//
// Solidity: function moduleCheck(address _from, address _to, uint256 _value, address _compliance) view returns(bool)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerSession) ModuleCheck(_from common.Address, _to common.Address, _value *big.Int, _compliance common.Address) (bool, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleCheck(&_AbstractModuleUpgradeable.CallOpts, _from, _to, _value, _compliance)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string _name)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AbstractModuleUpgradeable.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string _name)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) Name() (string, error) {
	return _AbstractModuleUpgradeable.Contract.Name(&_AbstractModuleUpgradeable.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string _name)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerSession) Name() (string, error) {
	return _AbstractModuleUpgradeable.Contract.Name(&_AbstractModuleUpgradeable.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbstractModuleUpgradeable.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) Owner() (common.Address, error) {
	return _AbstractModuleUpgradeable.Contract.Owner(&_AbstractModuleUpgradeable.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerSession) Owner() (common.Address, error) {
	return _AbstractModuleUpgradeable.Contract.Owner(&_AbstractModuleUpgradeable.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AbstractModuleUpgradeable.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) ProxiableUUID() ([32]byte, error) {
	return _AbstractModuleUpgradeable.Contract.ProxiableUUID(&_AbstractModuleUpgradeable.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableCallerSession) ProxiableUUID() ([32]byte, error) {
	return _AbstractModuleUpgradeable.Contract.ProxiableUUID(&_AbstractModuleUpgradeable.CallOpts)
}

// BindCompliance is a paid mutator transaction binding the contract method 0x4a932544.
//
// Solidity: function bindCompliance(address _compliance) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) BindCompliance(opts *bind.TransactOpts, _compliance common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "bindCompliance", _compliance)
}

// BindCompliance is a paid mutator transaction binding the contract method 0x4a932544.
//
// Solidity: function bindCompliance(address _compliance) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) BindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.BindCompliance(&_AbstractModuleUpgradeable.TransactOpts, _compliance)
}

// BindCompliance is a paid mutator transaction binding the contract method 0x4a932544.
//
// Solidity: function bindCompliance(address _compliance) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) BindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.BindCompliance(&_AbstractModuleUpgradeable.TransactOpts, _compliance)
}

// ModuleBurnAction is a paid mutator transaction binding the contract method 0x372491a2.
//
// Solidity: function moduleBurnAction(address _from, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) ModuleBurnAction(opts *bind.TransactOpts, _from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "moduleBurnAction", _from, _value)
}

// ModuleBurnAction is a paid mutator transaction binding the contract method 0x372491a2.
//
// Solidity: function moduleBurnAction(address _from, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) ModuleBurnAction(_from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleBurnAction(&_AbstractModuleUpgradeable.TransactOpts, _from, _value)
}

// ModuleBurnAction is a paid mutator transaction binding the contract method 0x372491a2.
//
// Solidity: function moduleBurnAction(address _from, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) ModuleBurnAction(_from common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleBurnAction(&_AbstractModuleUpgradeable.TransactOpts, _from, _value)
}

// ModuleMintAction is a paid mutator transaction binding the contract method 0xf104a8c9.
//
// Solidity: function moduleMintAction(address _to, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) ModuleMintAction(opts *bind.TransactOpts, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "moduleMintAction", _to, _value)
}

// ModuleMintAction is a paid mutator transaction binding the contract method 0xf104a8c9.
//
// Solidity: function moduleMintAction(address _to, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) ModuleMintAction(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleMintAction(&_AbstractModuleUpgradeable.TransactOpts, _to, _value)
}

// ModuleMintAction is a paid mutator transaction binding the contract method 0xf104a8c9.
//
// Solidity: function moduleMintAction(address _to, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) ModuleMintAction(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleMintAction(&_AbstractModuleUpgradeable.TransactOpts, _to, _value)
}

// ModuleTransferAction is a paid mutator transaction binding the contract method 0x2cb7e1ec.
//
// Solidity: function moduleTransferAction(address _from, address _to, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) ModuleTransferAction(opts *bind.TransactOpts, _from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "moduleTransferAction", _from, _to, _value)
}

// ModuleTransferAction is a paid mutator transaction binding the contract method 0x2cb7e1ec.
//
// Solidity: function moduleTransferAction(address _from, address _to, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) ModuleTransferAction(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleTransferAction(&_AbstractModuleUpgradeable.TransactOpts, _from, _to, _value)
}

// ModuleTransferAction is a paid mutator transaction binding the contract method 0x2cb7e1ec.
//
// Solidity: function moduleTransferAction(address _from, address _to, uint256 _value) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) ModuleTransferAction(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.ModuleTransferAction(&_AbstractModuleUpgradeable.TransactOpts, _from, _to, _value)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) RenounceOwnership() (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.RenounceOwnership(&_AbstractModuleUpgradeable.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.RenounceOwnership(&_AbstractModuleUpgradeable.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.TransferOwnership(&_AbstractModuleUpgradeable.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.TransferOwnership(&_AbstractModuleUpgradeable.TransactOpts, newOwner)
}

// UnbindCompliance is a paid mutator transaction binding the contract method 0x0694a5fb.
//
// Solidity: function unbindCompliance(address _compliance) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) UnbindCompliance(opts *bind.TransactOpts, _compliance common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "unbindCompliance", _compliance)
}

// UnbindCompliance is a paid mutator transaction binding the contract method 0x0694a5fb.
//
// Solidity: function unbindCompliance(address _compliance) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) UnbindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.UnbindCompliance(&_AbstractModuleUpgradeable.TransactOpts, _compliance)
}

// UnbindCompliance is a paid mutator transaction binding the contract method 0x0694a5fb.
//
// Solidity: function unbindCompliance(address _compliance) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) UnbindCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.UnbindCompliance(&_AbstractModuleUpgradeable.TransactOpts, _compliance)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) UpgradeTo(opts *bind.TransactOpts, newImplementation common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "upgradeTo", newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.UpgradeTo(&_AbstractModuleUpgradeable.TransactOpts, newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.UpgradeTo(&_AbstractModuleUpgradeable.TransactOpts, newImplementation)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.UpgradeToAndCall(&_AbstractModuleUpgradeable.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _AbstractModuleUpgradeable.Contract.UpgradeToAndCall(&_AbstractModuleUpgradeable.TransactOpts, newImplementation, data)
}

// AbstractModuleUpgradeableAdminChangedIterator is returned from FilterAdminChanged and is used to iterate over the raw logs and unpacked data for AdminChanged events raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableAdminChangedIterator struct {
	Event *AbstractModuleUpgradeableAdminChanged // Event containing the contract specifics and raw log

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
func (it *AbstractModuleUpgradeableAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractModuleUpgradeableAdminChanged)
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
		it.Event = new(AbstractModuleUpgradeableAdminChanged)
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
func (it *AbstractModuleUpgradeableAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractModuleUpgradeableAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractModuleUpgradeableAdminChanged represents a AdminChanged event raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableAdminChanged struct {
	PreviousAdmin common.Address
	NewAdmin      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAdminChanged is a free log retrieval operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) FilterAdminChanged(opts *bind.FilterOpts) (*AbstractModuleUpgradeableAdminChangedIterator, error) {

	logs, sub, err := _AbstractModuleUpgradeable.contract.FilterLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableAdminChangedIterator{contract: _AbstractModuleUpgradeable.contract, event: "AdminChanged", logs: logs, sub: sub}, nil
}

// WatchAdminChanged is a free log subscription operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) WatchAdminChanged(opts *bind.WatchOpts, sink chan<- *AbstractModuleUpgradeableAdminChanged) (event.Subscription, error) {

	logs, sub, err := _AbstractModuleUpgradeable.contract.WatchLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractModuleUpgradeableAdminChanged)
				if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "AdminChanged", log); err != nil {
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

// ParseAdminChanged is a log parse operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) ParseAdminChanged(log types.Log) (*AbstractModuleUpgradeableAdminChanged, error) {
	event := new(AbstractModuleUpgradeableAdminChanged)
	if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "AdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbstractModuleUpgradeableBeaconUpgradedIterator is returned from FilterBeaconUpgraded and is used to iterate over the raw logs and unpacked data for BeaconUpgraded events raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableBeaconUpgradedIterator struct {
	Event *AbstractModuleUpgradeableBeaconUpgraded // Event containing the contract specifics and raw log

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
func (it *AbstractModuleUpgradeableBeaconUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractModuleUpgradeableBeaconUpgraded)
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
		it.Event = new(AbstractModuleUpgradeableBeaconUpgraded)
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
func (it *AbstractModuleUpgradeableBeaconUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractModuleUpgradeableBeaconUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractModuleUpgradeableBeaconUpgraded represents a BeaconUpgraded event raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableBeaconUpgraded struct {
	Beacon common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBeaconUpgraded is a free log retrieval operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) FilterBeaconUpgraded(opts *bind.FilterOpts, beacon []common.Address) (*AbstractModuleUpgradeableBeaconUpgradedIterator, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.FilterLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableBeaconUpgradedIterator{contract: _AbstractModuleUpgradeable.contract, event: "BeaconUpgraded", logs: logs, sub: sub}, nil
}

// WatchBeaconUpgraded is a free log subscription operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) WatchBeaconUpgraded(opts *bind.WatchOpts, sink chan<- *AbstractModuleUpgradeableBeaconUpgraded, beacon []common.Address) (event.Subscription, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.WatchLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractModuleUpgradeableBeaconUpgraded)
				if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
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

// ParseBeaconUpgraded is a log parse operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) ParseBeaconUpgraded(log types.Log) (*AbstractModuleUpgradeableBeaconUpgraded, error) {
	event := new(AbstractModuleUpgradeableBeaconUpgraded)
	if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbstractModuleUpgradeableComplianceBoundIterator is returned from FilterComplianceBound and is used to iterate over the raw logs and unpacked data for ComplianceBound events raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableComplianceBoundIterator struct {
	Event *AbstractModuleUpgradeableComplianceBound // Event containing the contract specifics and raw log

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
func (it *AbstractModuleUpgradeableComplianceBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractModuleUpgradeableComplianceBound)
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
		it.Event = new(AbstractModuleUpgradeableComplianceBound)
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
func (it *AbstractModuleUpgradeableComplianceBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractModuleUpgradeableComplianceBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractModuleUpgradeableComplianceBound represents a ComplianceBound event raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableComplianceBound struct {
	Compliance common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterComplianceBound is a free log retrieval operation binding the contract event 0x1f7b76c58fb697eb53c6c7c1becb96911516a136e24d7ced386b2355358b75a3.
//
// Solidity: event ComplianceBound(address indexed _compliance)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) FilterComplianceBound(opts *bind.FilterOpts, _compliance []common.Address) (*AbstractModuleUpgradeableComplianceBoundIterator, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.FilterLogs(opts, "ComplianceBound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableComplianceBoundIterator{contract: _AbstractModuleUpgradeable.contract, event: "ComplianceBound", logs: logs, sub: sub}, nil
}

// WatchComplianceBound is a free log subscription operation binding the contract event 0x1f7b76c58fb697eb53c6c7c1becb96911516a136e24d7ced386b2355358b75a3.
//
// Solidity: event ComplianceBound(address indexed _compliance)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) WatchComplianceBound(opts *bind.WatchOpts, sink chan<- *AbstractModuleUpgradeableComplianceBound, _compliance []common.Address) (event.Subscription, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.WatchLogs(opts, "ComplianceBound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractModuleUpgradeableComplianceBound)
				if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "ComplianceBound", log); err != nil {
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
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) ParseComplianceBound(log types.Log) (*AbstractModuleUpgradeableComplianceBound, error) {
	event := new(AbstractModuleUpgradeableComplianceBound)
	if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "ComplianceBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbstractModuleUpgradeableComplianceUnboundIterator is returned from FilterComplianceUnbound and is used to iterate over the raw logs and unpacked data for ComplianceUnbound events raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableComplianceUnboundIterator struct {
	Event *AbstractModuleUpgradeableComplianceUnbound // Event containing the contract specifics and raw log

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
func (it *AbstractModuleUpgradeableComplianceUnboundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractModuleUpgradeableComplianceUnbound)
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
		it.Event = new(AbstractModuleUpgradeableComplianceUnbound)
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
func (it *AbstractModuleUpgradeableComplianceUnboundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractModuleUpgradeableComplianceUnboundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractModuleUpgradeableComplianceUnbound represents a ComplianceUnbound event raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableComplianceUnbound struct {
	Compliance common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterComplianceUnbound is a free log retrieval operation binding the contract event 0x408b49d9be1c914c52a0227e18a077e5a892dddf32a26cfa94a5d9708fad7718.
//
// Solidity: event ComplianceUnbound(address indexed _compliance)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) FilterComplianceUnbound(opts *bind.FilterOpts, _compliance []common.Address) (*AbstractModuleUpgradeableComplianceUnboundIterator, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.FilterLogs(opts, "ComplianceUnbound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableComplianceUnboundIterator{contract: _AbstractModuleUpgradeable.contract, event: "ComplianceUnbound", logs: logs, sub: sub}, nil
}

// WatchComplianceUnbound is a free log subscription operation binding the contract event 0x408b49d9be1c914c52a0227e18a077e5a892dddf32a26cfa94a5d9708fad7718.
//
// Solidity: event ComplianceUnbound(address indexed _compliance)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) WatchComplianceUnbound(opts *bind.WatchOpts, sink chan<- *AbstractModuleUpgradeableComplianceUnbound, _compliance []common.Address) (event.Subscription, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.WatchLogs(opts, "ComplianceUnbound", _complianceRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractModuleUpgradeableComplianceUnbound)
				if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "ComplianceUnbound", log); err != nil {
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
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) ParseComplianceUnbound(log types.Log) (*AbstractModuleUpgradeableComplianceUnbound, error) {
	event := new(AbstractModuleUpgradeableComplianceUnbound)
	if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "ComplianceUnbound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbstractModuleUpgradeableInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableInitializedIterator struct {
	Event *AbstractModuleUpgradeableInitialized // Event containing the contract specifics and raw log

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
func (it *AbstractModuleUpgradeableInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractModuleUpgradeableInitialized)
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
		it.Event = new(AbstractModuleUpgradeableInitialized)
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
func (it *AbstractModuleUpgradeableInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractModuleUpgradeableInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractModuleUpgradeableInitialized represents a Initialized event raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) FilterInitialized(opts *bind.FilterOpts) (*AbstractModuleUpgradeableInitializedIterator, error) {

	logs, sub, err := _AbstractModuleUpgradeable.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableInitializedIterator{contract: _AbstractModuleUpgradeable.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AbstractModuleUpgradeableInitialized) (event.Subscription, error) {

	logs, sub, err := _AbstractModuleUpgradeable.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractModuleUpgradeableInitialized)
				if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) ParseInitialized(log types.Log) (*AbstractModuleUpgradeableInitialized, error) {
	event := new(AbstractModuleUpgradeableInitialized)
	if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbstractModuleUpgradeableOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableOwnershipTransferredIterator struct {
	Event *AbstractModuleUpgradeableOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *AbstractModuleUpgradeableOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractModuleUpgradeableOwnershipTransferred)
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
		it.Event = new(AbstractModuleUpgradeableOwnershipTransferred)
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
func (it *AbstractModuleUpgradeableOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractModuleUpgradeableOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractModuleUpgradeableOwnershipTransferred represents a OwnershipTransferred event raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*AbstractModuleUpgradeableOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableOwnershipTransferredIterator{contract: _AbstractModuleUpgradeable.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *AbstractModuleUpgradeableOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractModuleUpgradeableOwnershipTransferred)
				if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) ParseOwnershipTransferred(log types.Log) (*AbstractModuleUpgradeableOwnershipTransferred, error) {
	event := new(AbstractModuleUpgradeableOwnershipTransferred)
	if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbstractModuleUpgradeableUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableUpgradedIterator struct {
	Event *AbstractModuleUpgradeableUpgraded // Event containing the contract specifics and raw log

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
func (it *AbstractModuleUpgradeableUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbstractModuleUpgradeableUpgraded)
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
		it.Event = new(AbstractModuleUpgradeableUpgraded)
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
func (it *AbstractModuleUpgradeableUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbstractModuleUpgradeableUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbstractModuleUpgradeableUpgraded represents a Upgraded event raised by the AbstractModuleUpgradeable contract.
type AbstractModuleUpgradeableUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*AbstractModuleUpgradeableUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &AbstractModuleUpgradeableUpgradedIterator{contract: _AbstractModuleUpgradeable.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *AbstractModuleUpgradeableUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _AbstractModuleUpgradeable.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbstractModuleUpgradeableUpgraded)
				if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "Upgraded", log); err != nil {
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

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_AbstractModuleUpgradeable *AbstractModuleUpgradeableFilterer) ParseUpgraded(log types.Log) (*AbstractModuleUpgradeableUpgraded, error) {
	event := new(AbstractModuleUpgradeableUpgraded)
	if err := _AbstractModuleUpgradeable.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
