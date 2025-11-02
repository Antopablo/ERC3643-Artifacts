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

// ITrustedIssuersRegistryMetaData contains all meta data concerning the ITrustedIssuersRegistry contract.
var ITrustedIssuersRegistryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIClaimIssuer\",\"name\":\"trustedIssuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"claimTopics\",\"type\":\"uint256[]\"}],\"name\":\"ClaimTopicsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIClaimIssuer\",\"name\":\"trustedIssuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"claimTopics\",\"type\":\"uint256[]\"}],\"name\":\"TrustedIssuerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIClaimIssuer\",\"name\":\"trustedIssuer\",\"type\":\"address\"}],\"name\":\"TrustedIssuerRemoved\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"contractIClaimIssuer\",\"name\":\"_trustedIssuer\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"_claimTopics\",\"type\":\"uint256[]\"}],\"name\":\"addTrustedIssuer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIClaimIssuer\",\"name\":\"_trustedIssuer\",\"type\":\"address\"}],\"name\":\"getTrustedIssuerClaimTopics\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTrustedIssuers\",\"outputs\":[{\"internalType\":\"contractIClaimIssuer[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"claimTopic\",\"type\":\"uint256\"}],\"name\":\"getTrustedIssuersForClaimTopic\",\"outputs\":[{\"internalType\":\"contractIClaimIssuer[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_issuer\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_claimTopic\",\"type\":\"uint256\"}],\"name\":\"hasClaimTopic\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_issuer\",\"type\":\"address\"}],\"name\":\"isTrustedIssuer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIClaimIssuer\",\"name\":\"_trustedIssuer\",\"type\":\"address\"}],\"name\":\"removeTrustedIssuer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIClaimIssuer\",\"name\":\"_trustedIssuer\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"_claimTopics\",\"type\":\"uint256[]\"}],\"name\":\"updateIssuerClaimTopics\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ITrustedIssuersRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use ITrustedIssuersRegistryMetaData.ABI instead.
var ITrustedIssuersRegistryABI = ITrustedIssuersRegistryMetaData.ABI

// ITrustedIssuersRegistry is an auto generated Go binding around an Ethereum contract.
type ITrustedIssuersRegistry struct {
	ITrustedIssuersRegistryCaller     // Read-only binding to the contract
	ITrustedIssuersRegistryTransactor // Write-only binding to the contract
	ITrustedIssuersRegistryFilterer   // Log filterer for contract events
}

// ITrustedIssuersRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ITrustedIssuersRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITrustedIssuersRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ITrustedIssuersRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITrustedIssuersRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ITrustedIssuersRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITrustedIssuersRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ITrustedIssuersRegistrySession struct {
	Contract     *ITrustedIssuersRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts            // Call options to use throughout this session
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// ITrustedIssuersRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ITrustedIssuersRegistryCallerSession struct {
	Contract *ITrustedIssuersRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                  // Call options to use throughout this session
}

// ITrustedIssuersRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ITrustedIssuersRegistryTransactorSession struct {
	Contract     *ITrustedIssuersRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                  // Transaction auth options to use throughout this session
}

// ITrustedIssuersRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ITrustedIssuersRegistryRaw struct {
	Contract *ITrustedIssuersRegistry // Generic contract binding to access the raw methods on
}

// ITrustedIssuersRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ITrustedIssuersRegistryCallerRaw struct {
	Contract *ITrustedIssuersRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// ITrustedIssuersRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ITrustedIssuersRegistryTransactorRaw struct {
	Contract *ITrustedIssuersRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewITrustedIssuersRegistry creates a new instance of ITrustedIssuersRegistry, bound to a specific deployed contract.
func NewITrustedIssuersRegistry(address common.Address, backend bind.ContractBackend) (*ITrustedIssuersRegistry, error) {
	contract, err := bindITrustedIssuersRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ITrustedIssuersRegistry{ITrustedIssuersRegistryCaller: ITrustedIssuersRegistryCaller{contract: contract}, ITrustedIssuersRegistryTransactor: ITrustedIssuersRegistryTransactor{contract: contract}, ITrustedIssuersRegistryFilterer: ITrustedIssuersRegistryFilterer{contract: contract}}, nil
}

// NewITrustedIssuersRegistryCaller creates a new read-only instance of ITrustedIssuersRegistry, bound to a specific deployed contract.
func NewITrustedIssuersRegistryCaller(address common.Address, caller bind.ContractCaller) (*ITrustedIssuersRegistryCaller, error) {
	contract, err := bindITrustedIssuersRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ITrustedIssuersRegistryCaller{contract: contract}, nil
}

// NewITrustedIssuersRegistryTransactor creates a new write-only instance of ITrustedIssuersRegistry, bound to a specific deployed contract.
func NewITrustedIssuersRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*ITrustedIssuersRegistryTransactor, error) {
	contract, err := bindITrustedIssuersRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ITrustedIssuersRegistryTransactor{contract: contract}, nil
}

// NewITrustedIssuersRegistryFilterer creates a new log filterer instance of ITrustedIssuersRegistry, bound to a specific deployed contract.
func NewITrustedIssuersRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*ITrustedIssuersRegistryFilterer, error) {
	contract, err := bindITrustedIssuersRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ITrustedIssuersRegistryFilterer{contract: contract}, nil
}

// bindITrustedIssuersRegistry binds a generic wrapper to an already deployed contract.
func bindITrustedIssuersRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ITrustedIssuersRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ITrustedIssuersRegistry.Contract.ITrustedIssuersRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.ITrustedIssuersRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.ITrustedIssuersRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ITrustedIssuersRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.contract.Transact(opts, method, params...)
}

// GetTrustedIssuerClaimTopics is a free data retrieval call binding the contract method 0xc28fb278.
//
// Solidity: function getTrustedIssuerClaimTopics(address _trustedIssuer) view returns(uint256[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCaller) GetTrustedIssuerClaimTopics(opts *bind.CallOpts, _trustedIssuer common.Address) ([]*big.Int, error) {
	var out []interface{}
	err := _ITrustedIssuersRegistry.contract.Call(opts, &out, "getTrustedIssuerClaimTopics", _trustedIssuer)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetTrustedIssuerClaimTopics is a free data retrieval call binding the contract method 0xc28fb278.
//
// Solidity: function getTrustedIssuerClaimTopics(address _trustedIssuer) view returns(uint256[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) GetTrustedIssuerClaimTopics(_trustedIssuer common.Address) ([]*big.Int, error) {
	return _ITrustedIssuersRegistry.Contract.GetTrustedIssuerClaimTopics(&_ITrustedIssuersRegistry.CallOpts, _trustedIssuer)
}

// GetTrustedIssuerClaimTopics is a free data retrieval call binding the contract method 0xc28fb278.
//
// Solidity: function getTrustedIssuerClaimTopics(address _trustedIssuer) view returns(uint256[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCallerSession) GetTrustedIssuerClaimTopics(_trustedIssuer common.Address) ([]*big.Int, error) {
	return _ITrustedIssuersRegistry.Contract.GetTrustedIssuerClaimTopics(&_ITrustedIssuersRegistry.CallOpts, _trustedIssuer)
}

// GetTrustedIssuers is a free data retrieval call binding the contract method 0xd9dd24c5.
//
// Solidity: function getTrustedIssuers() view returns(address[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCaller) GetTrustedIssuers(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _ITrustedIssuersRegistry.contract.Call(opts, &out, "getTrustedIssuers")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetTrustedIssuers is a free data retrieval call binding the contract method 0xd9dd24c5.
//
// Solidity: function getTrustedIssuers() view returns(address[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) GetTrustedIssuers() ([]common.Address, error) {
	return _ITrustedIssuersRegistry.Contract.GetTrustedIssuers(&_ITrustedIssuersRegistry.CallOpts)
}

// GetTrustedIssuers is a free data retrieval call binding the contract method 0xd9dd24c5.
//
// Solidity: function getTrustedIssuers() view returns(address[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCallerSession) GetTrustedIssuers() ([]common.Address, error) {
	return _ITrustedIssuersRegistry.Contract.GetTrustedIssuers(&_ITrustedIssuersRegistry.CallOpts)
}

// GetTrustedIssuersForClaimTopic is a free data retrieval call binding the contract method 0x52c111d1.
//
// Solidity: function getTrustedIssuersForClaimTopic(uint256 claimTopic) view returns(address[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCaller) GetTrustedIssuersForClaimTopic(opts *bind.CallOpts, claimTopic *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _ITrustedIssuersRegistry.contract.Call(opts, &out, "getTrustedIssuersForClaimTopic", claimTopic)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetTrustedIssuersForClaimTopic is a free data retrieval call binding the contract method 0x52c111d1.
//
// Solidity: function getTrustedIssuersForClaimTopic(uint256 claimTopic) view returns(address[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) GetTrustedIssuersForClaimTopic(claimTopic *big.Int) ([]common.Address, error) {
	return _ITrustedIssuersRegistry.Contract.GetTrustedIssuersForClaimTopic(&_ITrustedIssuersRegistry.CallOpts, claimTopic)
}

// GetTrustedIssuersForClaimTopic is a free data retrieval call binding the contract method 0x52c111d1.
//
// Solidity: function getTrustedIssuersForClaimTopic(uint256 claimTopic) view returns(address[])
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCallerSession) GetTrustedIssuersForClaimTopic(claimTopic *big.Int) ([]common.Address, error) {
	return _ITrustedIssuersRegistry.Contract.GetTrustedIssuersForClaimTopic(&_ITrustedIssuersRegistry.CallOpts, claimTopic)
}

// HasClaimTopic is a free data retrieval call binding the contract method 0x34a89987.
//
// Solidity: function hasClaimTopic(address _issuer, uint256 _claimTopic) view returns(bool)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCaller) HasClaimTopic(opts *bind.CallOpts, _issuer common.Address, _claimTopic *big.Int) (bool, error) {
	var out []interface{}
	err := _ITrustedIssuersRegistry.contract.Call(opts, &out, "hasClaimTopic", _issuer, _claimTopic)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasClaimTopic is a free data retrieval call binding the contract method 0x34a89987.
//
// Solidity: function hasClaimTopic(address _issuer, uint256 _claimTopic) view returns(bool)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) HasClaimTopic(_issuer common.Address, _claimTopic *big.Int) (bool, error) {
	return _ITrustedIssuersRegistry.Contract.HasClaimTopic(&_ITrustedIssuersRegistry.CallOpts, _issuer, _claimTopic)
}

// HasClaimTopic is a free data retrieval call binding the contract method 0x34a89987.
//
// Solidity: function hasClaimTopic(address _issuer, uint256 _claimTopic) view returns(bool)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCallerSession) HasClaimTopic(_issuer common.Address, _claimTopic *big.Int) (bool, error) {
	return _ITrustedIssuersRegistry.Contract.HasClaimTopic(&_ITrustedIssuersRegistry.CallOpts, _issuer, _claimTopic)
}

// IsTrustedIssuer is a free data retrieval call binding the contract method 0xef2ed1a4.
//
// Solidity: function isTrustedIssuer(address _issuer) view returns(bool)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCaller) IsTrustedIssuer(opts *bind.CallOpts, _issuer common.Address) (bool, error) {
	var out []interface{}
	err := _ITrustedIssuersRegistry.contract.Call(opts, &out, "isTrustedIssuer", _issuer)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTrustedIssuer is a free data retrieval call binding the contract method 0xef2ed1a4.
//
// Solidity: function isTrustedIssuer(address _issuer) view returns(bool)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) IsTrustedIssuer(_issuer common.Address) (bool, error) {
	return _ITrustedIssuersRegistry.Contract.IsTrustedIssuer(&_ITrustedIssuersRegistry.CallOpts, _issuer)
}

// IsTrustedIssuer is a free data retrieval call binding the contract method 0xef2ed1a4.
//
// Solidity: function isTrustedIssuer(address _issuer) view returns(bool)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryCallerSession) IsTrustedIssuer(_issuer common.Address) (bool, error) {
	return _ITrustedIssuersRegistry.Contract.IsTrustedIssuer(&_ITrustedIssuersRegistry.CallOpts, _issuer)
}

// AddTrustedIssuer is a paid mutator transaction binding the contract method 0x9f63ea98.
//
// Solidity: function addTrustedIssuer(address _trustedIssuer, uint256[] _claimTopics) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactor) AddTrustedIssuer(opts *bind.TransactOpts, _trustedIssuer common.Address, _claimTopics []*big.Int) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.contract.Transact(opts, "addTrustedIssuer", _trustedIssuer, _claimTopics)
}

// AddTrustedIssuer is a paid mutator transaction binding the contract method 0x9f63ea98.
//
// Solidity: function addTrustedIssuer(address _trustedIssuer, uint256[] _claimTopics) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) AddTrustedIssuer(_trustedIssuer common.Address, _claimTopics []*big.Int) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.AddTrustedIssuer(&_ITrustedIssuersRegistry.TransactOpts, _trustedIssuer, _claimTopics)
}

// AddTrustedIssuer is a paid mutator transaction binding the contract method 0x9f63ea98.
//
// Solidity: function addTrustedIssuer(address _trustedIssuer, uint256[] _claimTopics) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactorSession) AddTrustedIssuer(_trustedIssuer common.Address, _claimTopics []*big.Int) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.AddTrustedIssuer(&_ITrustedIssuersRegistry.TransactOpts, _trustedIssuer, _claimTopics)
}

// RemoveTrustedIssuer is a paid mutator transaction binding the contract method 0xb93d28eb.
//
// Solidity: function removeTrustedIssuer(address _trustedIssuer) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactor) RemoveTrustedIssuer(opts *bind.TransactOpts, _trustedIssuer common.Address) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.contract.Transact(opts, "removeTrustedIssuer", _trustedIssuer)
}

// RemoveTrustedIssuer is a paid mutator transaction binding the contract method 0xb93d28eb.
//
// Solidity: function removeTrustedIssuer(address _trustedIssuer) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) RemoveTrustedIssuer(_trustedIssuer common.Address) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.RemoveTrustedIssuer(&_ITrustedIssuersRegistry.TransactOpts, _trustedIssuer)
}

// RemoveTrustedIssuer is a paid mutator transaction binding the contract method 0xb93d28eb.
//
// Solidity: function removeTrustedIssuer(address _trustedIssuer) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactorSession) RemoveTrustedIssuer(_trustedIssuer common.Address) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.RemoveTrustedIssuer(&_ITrustedIssuersRegistry.TransactOpts, _trustedIssuer)
}

// UpdateIssuerClaimTopics is a paid mutator transaction binding the contract method 0x04bc7e84.
//
// Solidity: function updateIssuerClaimTopics(address _trustedIssuer, uint256[] _claimTopics) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactor) UpdateIssuerClaimTopics(opts *bind.TransactOpts, _trustedIssuer common.Address, _claimTopics []*big.Int) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.contract.Transact(opts, "updateIssuerClaimTopics", _trustedIssuer, _claimTopics)
}

// UpdateIssuerClaimTopics is a paid mutator transaction binding the contract method 0x04bc7e84.
//
// Solidity: function updateIssuerClaimTopics(address _trustedIssuer, uint256[] _claimTopics) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistrySession) UpdateIssuerClaimTopics(_trustedIssuer common.Address, _claimTopics []*big.Int) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.UpdateIssuerClaimTopics(&_ITrustedIssuersRegistry.TransactOpts, _trustedIssuer, _claimTopics)
}

// UpdateIssuerClaimTopics is a paid mutator transaction binding the contract method 0x04bc7e84.
//
// Solidity: function updateIssuerClaimTopics(address _trustedIssuer, uint256[] _claimTopics) returns()
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryTransactorSession) UpdateIssuerClaimTopics(_trustedIssuer common.Address, _claimTopics []*big.Int) (*types.Transaction, error) {
	return _ITrustedIssuersRegistry.Contract.UpdateIssuerClaimTopics(&_ITrustedIssuersRegistry.TransactOpts, _trustedIssuer, _claimTopics)
}

// ITrustedIssuersRegistryClaimTopicsUpdatedIterator is returned from FilterClaimTopicsUpdated and is used to iterate over the raw logs and unpacked data for ClaimTopicsUpdated events raised by the ITrustedIssuersRegistry contract.
type ITrustedIssuersRegistryClaimTopicsUpdatedIterator struct {
	Event *ITrustedIssuersRegistryClaimTopicsUpdated // Event containing the contract specifics and raw log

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
func (it *ITrustedIssuersRegistryClaimTopicsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITrustedIssuersRegistryClaimTopicsUpdated)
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
		it.Event = new(ITrustedIssuersRegistryClaimTopicsUpdated)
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
func (it *ITrustedIssuersRegistryClaimTopicsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITrustedIssuersRegistryClaimTopicsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITrustedIssuersRegistryClaimTopicsUpdated represents a ClaimTopicsUpdated event raised by the ITrustedIssuersRegistry contract.
type ITrustedIssuersRegistryClaimTopicsUpdated struct {
	TrustedIssuer common.Address
	ClaimTopics   []*big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterClaimTopicsUpdated is a free log retrieval operation binding the contract event 0xec753cfc52044f61676f18a11e500093a9f2b1cd5e4942bc476f2b0438159bcf.
//
// Solidity: event ClaimTopicsUpdated(address indexed trustedIssuer, uint256[] claimTopics)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) FilterClaimTopicsUpdated(opts *bind.FilterOpts, trustedIssuer []common.Address) (*ITrustedIssuersRegistryClaimTopicsUpdatedIterator, error) {

	var trustedIssuerRule []interface{}
	for _, trustedIssuerItem := range trustedIssuer {
		trustedIssuerRule = append(trustedIssuerRule, trustedIssuerItem)
	}

	logs, sub, err := _ITrustedIssuersRegistry.contract.FilterLogs(opts, "ClaimTopicsUpdated", trustedIssuerRule)
	if err != nil {
		return nil, err
	}
	return &ITrustedIssuersRegistryClaimTopicsUpdatedIterator{contract: _ITrustedIssuersRegistry.contract, event: "ClaimTopicsUpdated", logs: logs, sub: sub}, nil
}

// WatchClaimTopicsUpdated is a free log subscription operation binding the contract event 0xec753cfc52044f61676f18a11e500093a9f2b1cd5e4942bc476f2b0438159bcf.
//
// Solidity: event ClaimTopicsUpdated(address indexed trustedIssuer, uint256[] claimTopics)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) WatchClaimTopicsUpdated(opts *bind.WatchOpts, sink chan<- *ITrustedIssuersRegistryClaimTopicsUpdated, trustedIssuer []common.Address) (event.Subscription, error) {

	var trustedIssuerRule []interface{}
	for _, trustedIssuerItem := range trustedIssuer {
		trustedIssuerRule = append(trustedIssuerRule, trustedIssuerItem)
	}

	logs, sub, err := _ITrustedIssuersRegistry.contract.WatchLogs(opts, "ClaimTopicsUpdated", trustedIssuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITrustedIssuersRegistryClaimTopicsUpdated)
				if err := _ITrustedIssuersRegistry.contract.UnpackLog(event, "ClaimTopicsUpdated", log); err != nil {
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

// ParseClaimTopicsUpdated is a log parse operation binding the contract event 0xec753cfc52044f61676f18a11e500093a9f2b1cd5e4942bc476f2b0438159bcf.
//
// Solidity: event ClaimTopicsUpdated(address indexed trustedIssuer, uint256[] claimTopics)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) ParseClaimTopicsUpdated(log types.Log) (*ITrustedIssuersRegistryClaimTopicsUpdated, error) {
	event := new(ITrustedIssuersRegistryClaimTopicsUpdated)
	if err := _ITrustedIssuersRegistry.contract.UnpackLog(event, "ClaimTopicsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITrustedIssuersRegistryTrustedIssuerAddedIterator is returned from FilterTrustedIssuerAdded and is used to iterate over the raw logs and unpacked data for TrustedIssuerAdded events raised by the ITrustedIssuersRegistry contract.
type ITrustedIssuersRegistryTrustedIssuerAddedIterator struct {
	Event *ITrustedIssuersRegistryTrustedIssuerAdded // Event containing the contract specifics and raw log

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
func (it *ITrustedIssuersRegistryTrustedIssuerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITrustedIssuersRegistryTrustedIssuerAdded)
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
		it.Event = new(ITrustedIssuersRegistryTrustedIssuerAdded)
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
func (it *ITrustedIssuersRegistryTrustedIssuerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITrustedIssuersRegistryTrustedIssuerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITrustedIssuersRegistryTrustedIssuerAdded represents a TrustedIssuerAdded event raised by the ITrustedIssuersRegistry contract.
type ITrustedIssuersRegistryTrustedIssuerAdded struct {
	TrustedIssuer common.Address
	ClaimTopics   []*big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterTrustedIssuerAdded is a free log retrieval operation binding the contract event 0xfedc33fd34859594822c0ff6f3f4f9fc279cc6d5cae53068f706a088e4500872.
//
// Solidity: event TrustedIssuerAdded(address indexed trustedIssuer, uint256[] claimTopics)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) FilterTrustedIssuerAdded(opts *bind.FilterOpts, trustedIssuer []common.Address) (*ITrustedIssuersRegistryTrustedIssuerAddedIterator, error) {

	var trustedIssuerRule []interface{}
	for _, trustedIssuerItem := range trustedIssuer {
		trustedIssuerRule = append(trustedIssuerRule, trustedIssuerItem)
	}

	logs, sub, err := _ITrustedIssuersRegistry.contract.FilterLogs(opts, "TrustedIssuerAdded", trustedIssuerRule)
	if err != nil {
		return nil, err
	}
	return &ITrustedIssuersRegistryTrustedIssuerAddedIterator{contract: _ITrustedIssuersRegistry.contract, event: "TrustedIssuerAdded", logs: logs, sub: sub}, nil
}

// WatchTrustedIssuerAdded is a free log subscription operation binding the contract event 0xfedc33fd34859594822c0ff6f3f4f9fc279cc6d5cae53068f706a088e4500872.
//
// Solidity: event TrustedIssuerAdded(address indexed trustedIssuer, uint256[] claimTopics)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) WatchTrustedIssuerAdded(opts *bind.WatchOpts, sink chan<- *ITrustedIssuersRegistryTrustedIssuerAdded, trustedIssuer []common.Address) (event.Subscription, error) {

	var trustedIssuerRule []interface{}
	for _, trustedIssuerItem := range trustedIssuer {
		trustedIssuerRule = append(trustedIssuerRule, trustedIssuerItem)
	}

	logs, sub, err := _ITrustedIssuersRegistry.contract.WatchLogs(opts, "TrustedIssuerAdded", trustedIssuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITrustedIssuersRegistryTrustedIssuerAdded)
				if err := _ITrustedIssuersRegistry.contract.UnpackLog(event, "TrustedIssuerAdded", log); err != nil {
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

// ParseTrustedIssuerAdded is a log parse operation binding the contract event 0xfedc33fd34859594822c0ff6f3f4f9fc279cc6d5cae53068f706a088e4500872.
//
// Solidity: event TrustedIssuerAdded(address indexed trustedIssuer, uint256[] claimTopics)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) ParseTrustedIssuerAdded(log types.Log) (*ITrustedIssuersRegistryTrustedIssuerAdded, error) {
	event := new(ITrustedIssuersRegistryTrustedIssuerAdded)
	if err := _ITrustedIssuersRegistry.contract.UnpackLog(event, "TrustedIssuerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITrustedIssuersRegistryTrustedIssuerRemovedIterator is returned from FilterTrustedIssuerRemoved and is used to iterate over the raw logs and unpacked data for TrustedIssuerRemoved events raised by the ITrustedIssuersRegistry contract.
type ITrustedIssuersRegistryTrustedIssuerRemovedIterator struct {
	Event *ITrustedIssuersRegistryTrustedIssuerRemoved // Event containing the contract specifics and raw log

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
func (it *ITrustedIssuersRegistryTrustedIssuerRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITrustedIssuersRegistryTrustedIssuerRemoved)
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
		it.Event = new(ITrustedIssuersRegistryTrustedIssuerRemoved)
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
func (it *ITrustedIssuersRegistryTrustedIssuerRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITrustedIssuersRegistryTrustedIssuerRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITrustedIssuersRegistryTrustedIssuerRemoved represents a TrustedIssuerRemoved event raised by the ITrustedIssuersRegistry contract.
type ITrustedIssuersRegistryTrustedIssuerRemoved struct {
	TrustedIssuer common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterTrustedIssuerRemoved is a free log retrieval operation binding the contract event 0x2214ded40113cc3fb63fc206cafee88270b0a903dac7245d54efdde30ebb0321.
//
// Solidity: event TrustedIssuerRemoved(address indexed trustedIssuer)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) FilterTrustedIssuerRemoved(opts *bind.FilterOpts, trustedIssuer []common.Address) (*ITrustedIssuersRegistryTrustedIssuerRemovedIterator, error) {

	var trustedIssuerRule []interface{}
	for _, trustedIssuerItem := range trustedIssuer {
		trustedIssuerRule = append(trustedIssuerRule, trustedIssuerItem)
	}

	logs, sub, err := _ITrustedIssuersRegistry.contract.FilterLogs(opts, "TrustedIssuerRemoved", trustedIssuerRule)
	if err != nil {
		return nil, err
	}
	return &ITrustedIssuersRegistryTrustedIssuerRemovedIterator{contract: _ITrustedIssuersRegistry.contract, event: "TrustedIssuerRemoved", logs: logs, sub: sub}, nil
}

// WatchTrustedIssuerRemoved is a free log subscription operation binding the contract event 0x2214ded40113cc3fb63fc206cafee88270b0a903dac7245d54efdde30ebb0321.
//
// Solidity: event TrustedIssuerRemoved(address indexed trustedIssuer)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) WatchTrustedIssuerRemoved(opts *bind.WatchOpts, sink chan<- *ITrustedIssuersRegistryTrustedIssuerRemoved, trustedIssuer []common.Address) (event.Subscription, error) {

	var trustedIssuerRule []interface{}
	for _, trustedIssuerItem := range trustedIssuer {
		trustedIssuerRule = append(trustedIssuerRule, trustedIssuerItem)
	}

	logs, sub, err := _ITrustedIssuersRegistry.contract.WatchLogs(opts, "TrustedIssuerRemoved", trustedIssuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITrustedIssuersRegistryTrustedIssuerRemoved)
				if err := _ITrustedIssuersRegistry.contract.UnpackLog(event, "TrustedIssuerRemoved", log); err != nil {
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

// ParseTrustedIssuerRemoved is a log parse operation binding the contract event 0x2214ded40113cc3fb63fc206cafee88270b0a903dac7245d54efdde30ebb0321.
//
// Solidity: event TrustedIssuerRemoved(address indexed trustedIssuer)
func (_ITrustedIssuersRegistry *ITrustedIssuersRegistryFilterer) ParseTrustedIssuerRemoved(log types.Log) (*ITrustedIssuersRegistryTrustedIssuerRemoved, error) {
	event := new(ITrustedIssuersRegistryTrustedIssuerRemoved)
	if err := _ITrustedIssuersRegistry.contract.UnpackLog(event, "TrustedIssuerRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
