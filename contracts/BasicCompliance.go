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

// BasicComplianceMetaData contains all meta data concerning the BasicCompliance contract.
var BasicComplianceMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"AgentAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"AgentRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"TokenAgentAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"TokenAgentRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"TokenUnbound\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"addAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"addTokenAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"bindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"canTransfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"created\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"destroyed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"isAgent\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"isTokenAgent\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"isTokenBound\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agent\",\"type\":\"address\"}],\"name\":\"removeAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_agentAddress\",\"type\":\"address\"}],\"name\":\"removeTokenAgent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenBound\",\"outputs\":[{\"internalType\":\"contractIToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferred\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"unbindToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BasicComplianceABI is the input ABI used to generate the binding from.
// Deprecated: Use BasicComplianceMetaData.ABI instead.
var BasicComplianceABI = BasicComplianceMetaData.ABI

// BasicCompliance is an auto generated Go binding around an Ethereum contract.
type BasicCompliance struct {
	BasicComplianceCaller     // Read-only binding to the contract
	BasicComplianceTransactor // Write-only binding to the contract
	BasicComplianceFilterer   // Log filterer for contract events
}

// BasicComplianceCaller is an auto generated read-only Go binding around an Ethereum contract.
type BasicComplianceCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BasicComplianceTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BasicComplianceTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BasicComplianceFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BasicComplianceFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BasicComplianceSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BasicComplianceSession struct {
	Contract     *BasicCompliance  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BasicComplianceCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BasicComplianceCallerSession struct {
	Contract *BasicComplianceCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// BasicComplianceTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BasicComplianceTransactorSession struct {
	Contract     *BasicComplianceTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// BasicComplianceRaw is an auto generated low-level Go binding around an Ethereum contract.
type BasicComplianceRaw struct {
	Contract *BasicCompliance // Generic contract binding to access the raw methods on
}

// BasicComplianceCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BasicComplianceCallerRaw struct {
	Contract *BasicComplianceCaller // Generic read-only contract binding to access the raw methods on
}

// BasicComplianceTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BasicComplianceTransactorRaw struct {
	Contract *BasicComplianceTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBasicCompliance creates a new instance of BasicCompliance, bound to a specific deployed contract.
func NewBasicCompliance(address common.Address, backend bind.ContractBackend) (*BasicCompliance, error) {
	contract, err := bindBasicCompliance(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BasicCompliance{BasicComplianceCaller: BasicComplianceCaller{contract: contract}, BasicComplianceTransactor: BasicComplianceTransactor{contract: contract}, BasicComplianceFilterer: BasicComplianceFilterer{contract: contract}}, nil
}

// NewBasicComplianceCaller creates a new read-only instance of BasicCompliance, bound to a specific deployed contract.
func NewBasicComplianceCaller(address common.Address, caller bind.ContractCaller) (*BasicComplianceCaller, error) {
	contract, err := bindBasicCompliance(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BasicComplianceCaller{contract: contract}, nil
}

// NewBasicComplianceTransactor creates a new write-only instance of BasicCompliance, bound to a specific deployed contract.
func NewBasicComplianceTransactor(address common.Address, transactor bind.ContractTransactor) (*BasicComplianceTransactor, error) {
	contract, err := bindBasicCompliance(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BasicComplianceTransactor{contract: contract}, nil
}

// NewBasicComplianceFilterer creates a new log filterer instance of BasicCompliance, bound to a specific deployed contract.
func NewBasicComplianceFilterer(address common.Address, filterer bind.ContractFilterer) (*BasicComplianceFilterer, error) {
	contract, err := bindBasicCompliance(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BasicComplianceFilterer{contract: contract}, nil
}

// bindBasicCompliance binds a generic wrapper to an already deployed contract.
func bindBasicCompliance(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BasicComplianceMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BasicCompliance *BasicComplianceRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BasicCompliance.Contract.BasicComplianceCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BasicCompliance *BasicComplianceRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BasicCompliance.Contract.BasicComplianceTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BasicCompliance *BasicComplianceRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BasicCompliance.Contract.BasicComplianceTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BasicCompliance *BasicComplianceCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BasicCompliance.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BasicCompliance *BasicComplianceTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BasicCompliance.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BasicCompliance *BasicComplianceTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BasicCompliance.Contract.contract.Transact(opts, method, params...)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_BasicCompliance *BasicComplianceCaller) CanTransfer(opts *bind.CallOpts, _from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	var out []interface{}
	err := _BasicCompliance.contract.Call(opts, &out, "canTransfer", _from, _to, _amount)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_BasicCompliance *BasicComplianceSession) CanTransfer(_from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	return _BasicCompliance.Contract.CanTransfer(&_BasicCompliance.CallOpts, _from, _to, _amount)
}

// CanTransfer is a free data retrieval call binding the contract method 0xe46638e6.
//
// Solidity: function canTransfer(address _from, address _to, uint256 _amount) view returns(bool)
func (_BasicCompliance *BasicComplianceCallerSession) CanTransfer(_from common.Address, _to common.Address, _amount *big.Int) (bool, error) {
	return _BasicCompliance.Contract.CanTransfer(&_BasicCompliance.CallOpts, _from, _to, _amount)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_BasicCompliance *BasicComplianceCaller) IsAgent(opts *bind.CallOpts, _agent common.Address) (bool, error) {
	var out []interface{}
	err := _BasicCompliance.contract.Call(opts, &out, "isAgent", _agent)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_BasicCompliance *BasicComplianceSession) IsAgent(_agent common.Address) (bool, error) {
	return _BasicCompliance.Contract.IsAgent(&_BasicCompliance.CallOpts, _agent)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_BasicCompliance *BasicComplianceCallerSession) IsAgent(_agent common.Address) (bool, error) {
	return _BasicCompliance.Contract.IsAgent(&_BasicCompliance.CallOpts, _agent)
}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_BasicCompliance *BasicComplianceCaller) IsTokenAgent(opts *bind.CallOpts, _agentAddress common.Address) (bool, error) {
	var out []interface{}
	err := _BasicCompliance.contract.Call(opts, &out, "isTokenAgent", _agentAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_BasicCompliance *BasicComplianceSession) IsTokenAgent(_agentAddress common.Address) (bool, error) {
	return _BasicCompliance.Contract.IsTokenAgent(&_BasicCompliance.CallOpts, _agentAddress)
}

// IsTokenAgent is a free data retrieval call binding the contract method 0x346531fa.
//
// Solidity: function isTokenAgent(address _agentAddress) view returns(bool)
func (_BasicCompliance *BasicComplianceCallerSession) IsTokenAgent(_agentAddress common.Address) (bool, error) {
	return _BasicCompliance.Contract.IsTokenAgent(&_BasicCompliance.CallOpts, _agentAddress)
}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_BasicCompliance *BasicComplianceCaller) IsTokenBound(opts *bind.CallOpts, _token common.Address) (bool, error) {
	var out []interface{}
	err := _BasicCompliance.contract.Call(opts, &out, "isTokenBound", _token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_BasicCompliance *BasicComplianceSession) IsTokenBound(_token common.Address) (bool, error) {
	return _BasicCompliance.Contract.IsTokenBound(&_BasicCompliance.CallOpts, _token)
}

// IsTokenBound is a free data retrieval call binding the contract method 0x993e8b95.
//
// Solidity: function isTokenBound(address _token) view returns(bool)
func (_BasicCompliance *BasicComplianceCallerSession) IsTokenBound(_token common.Address) (bool, error) {
	return _BasicCompliance.Contract.IsTokenBound(&_BasicCompliance.CallOpts, _token)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BasicCompliance *BasicComplianceCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BasicCompliance.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BasicCompliance *BasicComplianceSession) Owner() (common.Address, error) {
	return _BasicCompliance.Contract.Owner(&_BasicCompliance.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BasicCompliance *BasicComplianceCallerSession) Owner() (common.Address, error) {
	return _BasicCompliance.Contract.Owner(&_BasicCompliance.CallOpts)
}

// TokenBound is a free data retrieval call binding the contract method 0x93e62f07.
//
// Solidity: function tokenBound() view returns(address)
func (_BasicCompliance *BasicComplianceCaller) TokenBound(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BasicCompliance.contract.Call(opts, &out, "tokenBound")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenBound is a free data retrieval call binding the contract method 0x93e62f07.
//
// Solidity: function tokenBound() view returns(address)
func (_BasicCompliance *BasicComplianceSession) TokenBound() (common.Address, error) {
	return _BasicCompliance.Contract.TokenBound(&_BasicCompliance.CallOpts)
}

// TokenBound is a free data retrieval call binding the contract method 0x93e62f07.
//
// Solidity: function tokenBound() view returns(address)
func (_BasicCompliance *BasicComplianceCallerSession) TokenBound() (common.Address, error) {
	return _BasicCompliance.Contract.TokenBound(&_BasicCompliance.CallOpts)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_BasicCompliance *BasicComplianceTransactor) AddAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "addAgent", _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_BasicCompliance *BasicComplianceSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.AddAgent(&_BasicCompliance.TransactOpts, _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.AddAgent(&_BasicCompliance.TransactOpts, _agent)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_BasicCompliance *BasicComplianceTransactor) AddTokenAgent(opts *bind.TransactOpts, _agentAddress common.Address) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "addTokenAgent", _agentAddress)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_BasicCompliance *BasicComplianceSession) AddTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.AddTokenAgent(&_BasicCompliance.TransactOpts, _agentAddress)
}

// AddTokenAgent is a paid mutator transaction binding the contract method 0xff3e6954.
//
// Solidity: function addTokenAgent(address _agentAddress) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) AddTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.AddTokenAgent(&_BasicCompliance.TransactOpts, _agentAddress)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_BasicCompliance *BasicComplianceTransactor) BindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "bindToken", _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_BasicCompliance *BasicComplianceSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.BindToken(&_BasicCompliance.TransactOpts, _token)
}

// BindToken is a paid mutator transaction binding the contract method 0x3ff5aa02.
//
// Solidity: function bindToken(address _token) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) BindToken(_token common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.BindToken(&_BasicCompliance.TransactOpts, _token)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceTransactor) Created(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "created", _to, _amount)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceSession) Created(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.Contract.Created(&_BasicCompliance.TransactOpts, _to, _amount)
}

// Created is a paid mutator transaction binding the contract method 0x5f8dead3.
//
// Solidity: function created(address _to, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) Created(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.Contract.Created(&_BasicCompliance.TransactOpts, _to, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceTransactor) Destroyed(opts *bind.TransactOpts, _from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "destroyed", _from, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceSession) Destroyed(_from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.Contract.Destroyed(&_BasicCompliance.TransactOpts, _from, _amount)
}

// Destroyed is a paid mutator transaction binding the contract method 0x8d2ea772.
//
// Solidity: function destroyed(address _from, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) Destroyed(_from common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.Contract.Destroyed(&_BasicCompliance.TransactOpts, _from, _amount)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_BasicCompliance *BasicComplianceTransactor) RemoveAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "removeAgent", _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_BasicCompliance *BasicComplianceSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.RemoveAgent(&_BasicCompliance.TransactOpts, _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.RemoveAgent(&_BasicCompliance.TransactOpts, _agent)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_BasicCompliance *BasicComplianceTransactor) RemoveTokenAgent(opts *bind.TransactOpts, _agentAddress common.Address) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "removeTokenAgent", _agentAddress)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_BasicCompliance *BasicComplianceSession) RemoveTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.RemoveTokenAgent(&_BasicCompliance.TransactOpts, _agentAddress)
}

// RemoveTokenAgent is a paid mutator transaction binding the contract method 0xcdde2932.
//
// Solidity: function removeTokenAgent(address _agentAddress) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) RemoveTokenAgent(_agentAddress common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.RemoveTokenAgent(&_BasicCompliance.TransactOpts, _agentAddress)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_BasicCompliance *BasicComplianceTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_BasicCompliance *BasicComplianceSession) RenounceOwnership() (*types.Transaction, error) {
	return _BasicCompliance.Contract.RenounceOwnership(&_BasicCompliance.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_BasicCompliance *BasicComplianceTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _BasicCompliance.Contract.RenounceOwnership(&_BasicCompliance.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BasicCompliance *BasicComplianceTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BasicCompliance *BasicComplianceSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.TransferOwnership(&_BasicCompliance.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.TransferOwnership(&_BasicCompliance.TransactOpts, newOwner)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceTransactor) Transferred(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "transferred", _from, _to, _amount)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceSession) Transferred(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.Contract.Transferred(&_BasicCompliance.TransactOpts, _from, _to, _amount)
}

// Transferred is a paid mutator transaction binding the contract method 0x8baf29b4.
//
// Solidity: function transferred(address _from, address _to, uint256 _amount) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) Transferred(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _BasicCompliance.Contract.Transferred(&_BasicCompliance.TransactOpts, _from, _to, _amount)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_BasicCompliance *BasicComplianceTransactor) UnbindToken(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _BasicCompliance.contract.Transact(opts, "unbindToken", _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_BasicCompliance *BasicComplianceSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.UnbindToken(&_BasicCompliance.TransactOpts, _token)
}

// UnbindToken is a paid mutator transaction binding the contract method 0x40db3b50.
//
// Solidity: function unbindToken(address _token) returns()
func (_BasicCompliance *BasicComplianceTransactorSession) UnbindToken(_token common.Address) (*types.Transaction, error) {
	return _BasicCompliance.Contract.UnbindToken(&_BasicCompliance.TransactOpts, _token)
}

// BasicComplianceAgentAddedIterator is returned from FilterAgentAdded and is used to iterate over the raw logs and unpacked data for AgentAdded events raised by the BasicCompliance contract.
type BasicComplianceAgentAddedIterator struct {
	Event *BasicComplianceAgentAdded // Event containing the contract specifics and raw log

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
func (it *BasicComplianceAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BasicComplianceAgentAdded)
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
		it.Event = new(BasicComplianceAgentAdded)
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
func (it *BasicComplianceAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BasicComplianceAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BasicComplianceAgentAdded represents a AgentAdded event raised by the BasicCompliance contract.
type BasicComplianceAgentAdded struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentAdded is a free log retrieval operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_BasicCompliance *BasicComplianceFilterer) FilterAgentAdded(opts *bind.FilterOpts, _agent []common.Address) (*BasicComplianceAgentAddedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _BasicCompliance.contract.FilterLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return &BasicComplianceAgentAddedIterator{contract: _BasicCompliance.contract, event: "AgentAdded", logs: logs, sub: sub}, nil
}

// WatchAgentAdded is a free log subscription operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_BasicCompliance *BasicComplianceFilterer) WatchAgentAdded(opts *bind.WatchOpts, sink chan<- *BasicComplianceAgentAdded, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _BasicCompliance.contract.WatchLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BasicComplianceAgentAdded)
				if err := _BasicCompliance.contract.UnpackLog(event, "AgentAdded", log); err != nil {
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
func (_BasicCompliance *BasicComplianceFilterer) ParseAgentAdded(log types.Log) (*BasicComplianceAgentAdded, error) {
	event := new(BasicComplianceAgentAdded)
	if err := _BasicCompliance.contract.UnpackLog(event, "AgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BasicComplianceAgentRemovedIterator is returned from FilterAgentRemoved and is used to iterate over the raw logs and unpacked data for AgentRemoved events raised by the BasicCompliance contract.
type BasicComplianceAgentRemovedIterator struct {
	Event *BasicComplianceAgentRemoved // Event containing the contract specifics and raw log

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
func (it *BasicComplianceAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BasicComplianceAgentRemoved)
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
		it.Event = new(BasicComplianceAgentRemoved)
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
func (it *BasicComplianceAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BasicComplianceAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BasicComplianceAgentRemoved represents a AgentRemoved event raised by the BasicCompliance contract.
type BasicComplianceAgentRemoved struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentRemoved is a free log retrieval operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_BasicCompliance *BasicComplianceFilterer) FilterAgentRemoved(opts *bind.FilterOpts, _agent []common.Address) (*BasicComplianceAgentRemovedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _BasicCompliance.contract.FilterLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return &BasicComplianceAgentRemovedIterator{contract: _BasicCompliance.contract, event: "AgentRemoved", logs: logs, sub: sub}, nil
}

// WatchAgentRemoved is a free log subscription operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_BasicCompliance *BasicComplianceFilterer) WatchAgentRemoved(opts *bind.WatchOpts, sink chan<- *BasicComplianceAgentRemoved, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _BasicCompliance.contract.WatchLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BasicComplianceAgentRemoved)
				if err := _BasicCompliance.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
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
func (_BasicCompliance *BasicComplianceFilterer) ParseAgentRemoved(log types.Log) (*BasicComplianceAgentRemoved, error) {
	event := new(BasicComplianceAgentRemoved)
	if err := _BasicCompliance.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BasicComplianceOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the BasicCompliance contract.
type BasicComplianceOwnershipTransferredIterator struct {
	Event *BasicComplianceOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *BasicComplianceOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BasicComplianceOwnershipTransferred)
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
		it.Event = new(BasicComplianceOwnershipTransferred)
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
func (it *BasicComplianceOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BasicComplianceOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BasicComplianceOwnershipTransferred represents a OwnershipTransferred event raised by the BasicCompliance contract.
type BasicComplianceOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BasicCompliance *BasicComplianceFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*BasicComplianceOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BasicCompliance.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &BasicComplianceOwnershipTransferredIterator{contract: _BasicCompliance.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BasicCompliance *BasicComplianceFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *BasicComplianceOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BasicCompliance.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BasicComplianceOwnershipTransferred)
				if err := _BasicCompliance.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_BasicCompliance *BasicComplianceFilterer) ParseOwnershipTransferred(log types.Log) (*BasicComplianceOwnershipTransferred, error) {
	event := new(BasicComplianceOwnershipTransferred)
	if err := _BasicCompliance.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BasicComplianceTokenAgentAddedIterator is returned from FilterTokenAgentAdded and is used to iterate over the raw logs and unpacked data for TokenAgentAdded events raised by the BasicCompliance contract.
type BasicComplianceTokenAgentAddedIterator struct {
	Event *BasicComplianceTokenAgentAdded // Event containing the contract specifics and raw log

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
func (it *BasicComplianceTokenAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BasicComplianceTokenAgentAdded)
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
		it.Event = new(BasicComplianceTokenAgentAdded)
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
func (it *BasicComplianceTokenAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BasicComplianceTokenAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BasicComplianceTokenAgentAdded represents a TokenAgentAdded event raised by the BasicCompliance contract.
type BasicComplianceTokenAgentAdded struct {
	AgentAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTokenAgentAdded is a free log retrieval operation binding the contract event 0xd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d.
//
// Solidity: event TokenAgentAdded(address _agentAddress)
func (_BasicCompliance *BasicComplianceFilterer) FilterTokenAgentAdded(opts *bind.FilterOpts) (*BasicComplianceTokenAgentAddedIterator, error) {

	logs, sub, err := _BasicCompliance.contract.FilterLogs(opts, "TokenAgentAdded")
	if err != nil {
		return nil, err
	}
	return &BasicComplianceTokenAgentAddedIterator{contract: _BasicCompliance.contract, event: "TokenAgentAdded", logs: logs, sub: sub}, nil
}

// WatchTokenAgentAdded is a free log subscription operation binding the contract event 0xd62c45e13ac30396aceb3ad37c89bd1ba9048032fe61679000e92eb93dbfd67d.
//
// Solidity: event TokenAgentAdded(address _agentAddress)
func (_BasicCompliance *BasicComplianceFilterer) WatchTokenAgentAdded(opts *bind.WatchOpts, sink chan<- *BasicComplianceTokenAgentAdded) (event.Subscription, error) {

	logs, sub, err := _BasicCompliance.contract.WatchLogs(opts, "TokenAgentAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BasicComplianceTokenAgentAdded)
				if err := _BasicCompliance.contract.UnpackLog(event, "TokenAgentAdded", log); err != nil {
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
func (_BasicCompliance *BasicComplianceFilterer) ParseTokenAgentAdded(log types.Log) (*BasicComplianceTokenAgentAdded, error) {
	event := new(BasicComplianceTokenAgentAdded)
	if err := _BasicCompliance.contract.UnpackLog(event, "TokenAgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BasicComplianceTokenAgentRemovedIterator is returned from FilterTokenAgentRemoved and is used to iterate over the raw logs and unpacked data for TokenAgentRemoved events raised by the BasicCompliance contract.
type BasicComplianceTokenAgentRemovedIterator struct {
	Event *BasicComplianceTokenAgentRemoved // Event containing the contract specifics and raw log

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
func (it *BasicComplianceTokenAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BasicComplianceTokenAgentRemoved)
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
		it.Event = new(BasicComplianceTokenAgentRemoved)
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
func (it *BasicComplianceTokenAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BasicComplianceTokenAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BasicComplianceTokenAgentRemoved represents a TokenAgentRemoved event raised by the BasicCompliance contract.
type BasicComplianceTokenAgentRemoved struct {
	AgentAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTokenAgentRemoved is a free log retrieval operation binding the contract event 0x6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a6.
//
// Solidity: event TokenAgentRemoved(address _agentAddress)
func (_BasicCompliance *BasicComplianceFilterer) FilterTokenAgentRemoved(opts *bind.FilterOpts) (*BasicComplianceTokenAgentRemovedIterator, error) {

	logs, sub, err := _BasicCompliance.contract.FilterLogs(opts, "TokenAgentRemoved")
	if err != nil {
		return nil, err
	}
	return &BasicComplianceTokenAgentRemovedIterator{contract: _BasicCompliance.contract, event: "TokenAgentRemoved", logs: logs, sub: sub}, nil
}

// WatchTokenAgentRemoved is a free log subscription operation binding the contract event 0x6a659bb87bb23efbdc295f8eed8ae8c4379bfb77660ced2ef0f3d7d26b05c6a6.
//
// Solidity: event TokenAgentRemoved(address _agentAddress)
func (_BasicCompliance *BasicComplianceFilterer) WatchTokenAgentRemoved(opts *bind.WatchOpts, sink chan<- *BasicComplianceTokenAgentRemoved) (event.Subscription, error) {

	logs, sub, err := _BasicCompliance.contract.WatchLogs(opts, "TokenAgentRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BasicComplianceTokenAgentRemoved)
				if err := _BasicCompliance.contract.UnpackLog(event, "TokenAgentRemoved", log); err != nil {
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
func (_BasicCompliance *BasicComplianceFilterer) ParseTokenAgentRemoved(log types.Log) (*BasicComplianceTokenAgentRemoved, error) {
	event := new(BasicComplianceTokenAgentRemoved)
	if err := _BasicCompliance.contract.UnpackLog(event, "TokenAgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BasicComplianceTokenBoundIterator is returned from FilterTokenBound and is used to iterate over the raw logs and unpacked data for TokenBound events raised by the BasicCompliance contract.
type BasicComplianceTokenBoundIterator struct {
	Event *BasicComplianceTokenBound // Event containing the contract specifics and raw log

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
func (it *BasicComplianceTokenBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BasicComplianceTokenBound)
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
		it.Event = new(BasicComplianceTokenBound)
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
func (it *BasicComplianceTokenBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BasicComplianceTokenBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BasicComplianceTokenBound represents a TokenBound event raised by the BasicCompliance contract.
type BasicComplianceTokenBound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenBound is a free log retrieval operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_BasicCompliance *BasicComplianceFilterer) FilterTokenBound(opts *bind.FilterOpts) (*BasicComplianceTokenBoundIterator, error) {

	logs, sub, err := _BasicCompliance.contract.FilterLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return &BasicComplianceTokenBoundIterator{contract: _BasicCompliance.contract, event: "TokenBound", logs: logs, sub: sub}, nil
}

// WatchTokenBound is a free log subscription operation binding the contract event 0x2de35142b19ed5a07796cf30791959c592018f70b1d2d7c460eef8ffe713692b.
//
// Solidity: event TokenBound(address _token)
func (_BasicCompliance *BasicComplianceFilterer) WatchTokenBound(opts *bind.WatchOpts, sink chan<- *BasicComplianceTokenBound) (event.Subscription, error) {

	logs, sub, err := _BasicCompliance.contract.WatchLogs(opts, "TokenBound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BasicComplianceTokenBound)
				if err := _BasicCompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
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
func (_BasicCompliance *BasicComplianceFilterer) ParseTokenBound(log types.Log) (*BasicComplianceTokenBound, error) {
	event := new(BasicComplianceTokenBound)
	if err := _BasicCompliance.contract.UnpackLog(event, "TokenBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BasicComplianceTokenUnboundIterator is returned from FilterTokenUnbound and is used to iterate over the raw logs and unpacked data for TokenUnbound events raised by the BasicCompliance contract.
type BasicComplianceTokenUnboundIterator struct {
	Event *BasicComplianceTokenUnbound // Event containing the contract specifics and raw log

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
func (it *BasicComplianceTokenUnboundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BasicComplianceTokenUnbound)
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
		it.Event = new(BasicComplianceTokenUnbound)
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
func (it *BasicComplianceTokenUnboundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BasicComplianceTokenUnboundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BasicComplianceTokenUnbound represents a TokenUnbound event raised by the BasicCompliance contract.
type BasicComplianceTokenUnbound struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTokenUnbound is a free log retrieval operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_BasicCompliance *BasicComplianceFilterer) FilterTokenUnbound(opts *bind.FilterOpts) (*BasicComplianceTokenUnboundIterator, error) {

	logs, sub, err := _BasicCompliance.contract.FilterLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return &BasicComplianceTokenUnboundIterator{contract: _BasicCompliance.contract, event: "TokenUnbound", logs: logs, sub: sub}, nil
}

// WatchTokenUnbound is a free log subscription operation binding the contract event 0x28a4ca7134a3b3f9aff286e79ad3daadb4a06d1b43d037a3a98bdc074edd9b7a.
//
// Solidity: event TokenUnbound(address _token)
func (_BasicCompliance *BasicComplianceFilterer) WatchTokenUnbound(opts *bind.WatchOpts, sink chan<- *BasicComplianceTokenUnbound) (event.Subscription, error) {

	logs, sub, err := _BasicCompliance.contract.WatchLogs(opts, "TokenUnbound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BasicComplianceTokenUnbound)
				if err := _BasicCompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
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
func (_BasicCompliance *BasicComplianceFilterer) ParseTokenUnbound(log types.Log) (*BasicComplianceTokenUnbound, error) {
	event := new(BasicComplianceTokenUnbound)
	if err := _BasicCompliance.contract.UnpackLog(event, "TokenUnbound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
