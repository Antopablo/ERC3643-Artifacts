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

// IIdentityRegistryMetaData contains all meta data concerning the IIdentityRegistry contract.
var IIdentityRegistryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"claimTopicsRegistry\",\"type\":\"address\"}],\"name\":\"ClaimTopicsRegistrySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"investorAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint16\",\"name\":\"country\",\"type\":\"uint16\"}],\"name\":\"CountryUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"investorAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"identity\",\"type\":\"address\"}],\"name\":\"IdentityRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"investorAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"identity\",\"type\":\"address\"}],\"name\":\"IdentityRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"identityStorage\",\"type\":\"address\"}],\"name\":\"IdentityStorageSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"oldIdentity\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"newIdentity\",\"type\":\"address\"}],\"name\":\"IdentityUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"trustedIssuersRegistry\",\"type\":\"address\"}],\"name\":\"TrustedIssuersRegistrySet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_userAddresses\",\"type\":\"address[]\"},{\"internalType\":\"contractIIdentity[]\",\"name\":\"_identities\",\"type\":\"address[]\"},{\"internalType\":\"uint16[]\",\"name\":\"_countries\",\"type\":\"uint16[]\"}],\"name\":\"batchRegisterIdentity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"contains\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"deleteIdentity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"identity\",\"outputs\":[{\"internalType\":\"contractIIdentity\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"identityStorage\",\"outputs\":[{\"internalType\":\"contractIIdentityRegistryStorage\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"investorCountry\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"isVerified\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"issuersRegistry\",\"outputs\":[{\"internalType\":\"contractITrustedIssuersRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"contractIIdentity\",\"name\":\"_identity\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"_country\",\"type\":\"uint16\"}],\"name\":\"registerIdentity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_claimTopicsRegistry\",\"type\":\"address\"}],\"name\":\"setClaimTopicsRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_identityRegistryStorage\",\"type\":\"address\"}],\"name\":\"setIdentityRegistryStorage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_trustedIssuersRegistry\",\"type\":\"address\"}],\"name\":\"setTrustedIssuersRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"topicsRegistry\",\"outputs\":[{\"internalType\":\"contractIClaimTopicsRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"_country\",\"type\":\"uint16\"}],\"name\":\"updateCountry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"contractIIdentity\",\"name\":\"_identity\",\"type\":\"address\"}],\"name\":\"updateIdentity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IIdentityRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use IIdentityRegistryMetaData.ABI instead.
var IIdentityRegistryABI = IIdentityRegistryMetaData.ABI

// IIdentityRegistry is an auto generated Go binding around an Ethereum contract.
type IIdentityRegistry struct {
	IIdentityRegistryCaller     // Read-only binding to the contract
	IIdentityRegistryTransactor // Write-only binding to the contract
	IIdentityRegistryFilterer   // Log filterer for contract events
}

// IIdentityRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IIdentityRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdentityRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IIdentityRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdentityRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IIdentityRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdentityRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IIdentityRegistrySession struct {
	Contract     *IIdentityRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// IIdentityRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IIdentityRegistryCallerSession struct {
	Contract *IIdentityRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// IIdentityRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IIdentityRegistryTransactorSession struct {
	Contract     *IIdentityRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// IIdentityRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IIdentityRegistryRaw struct {
	Contract *IIdentityRegistry // Generic contract binding to access the raw methods on
}

// IIdentityRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IIdentityRegistryCallerRaw struct {
	Contract *IIdentityRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// IIdentityRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IIdentityRegistryTransactorRaw struct {
	Contract *IIdentityRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIIdentityRegistry creates a new instance of IIdentityRegistry, bound to a specific deployed contract.
func NewIIdentityRegistry(address common.Address, backend bind.ContractBackend) (*IIdentityRegistry, error) {
	contract, err := bindIIdentityRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistry{IIdentityRegistryCaller: IIdentityRegistryCaller{contract: contract}, IIdentityRegistryTransactor: IIdentityRegistryTransactor{contract: contract}, IIdentityRegistryFilterer: IIdentityRegistryFilterer{contract: contract}}, nil
}

// NewIIdentityRegistryCaller creates a new read-only instance of IIdentityRegistry, bound to a specific deployed contract.
func NewIIdentityRegistryCaller(address common.Address, caller bind.ContractCaller) (*IIdentityRegistryCaller, error) {
	contract, err := bindIIdentityRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryCaller{contract: contract}, nil
}

// NewIIdentityRegistryTransactor creates a new write-only instance of IIdentityRegistry, bound to a specific deployed contract.
func NewIIdentityRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*IIdentityRegistryTransactor, error) {
	contract, err := bindIIdentityRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryTransactor{contract: contract}, nil
}

// NewIIdentityRegistryFilterer creates a new log filterer instance of IIdentityRegistry, bound to a specific deployed contract.
func NewIIdentityRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*IIdentityRegistryFilterer, error) {
	contract, err := bindIIdentityRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryFilterer{contract: contract}, nil
}

// bindIIdentityRegistry binds a generic wrapper to an already deployed contract.
func bindIIdentityRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IIdentityRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIdentityRegistry *IIdentityRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIdentityRegistry.Contract.IIdentityRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIdentityRegistry *IIdentityRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.IIdentityRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIdentityRegistry *IIdentityRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.IIdentityRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIdentityRegistry *IIdentityRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIdentityRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIdentityRegistry *IIdentityRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIdentityRegistry *IIdentityRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.contract.Transact(opts, method, params...)
}

// Contains is a free data retrieval call binding the contract method 0x5dbe47e8.
//
// Solidity: function contains(address _userAddress) view returns(bool)
func (_IIdentityRegistry *IIdentityRegistryCaller) Contains(opts *bind.CallOpts, _userAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IIdentityRegistry.contract.Call(opts, &out, "contains", _userAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Contains is a free data retrieval call binding the contract method 0x5dbe47e8.
//
// Solidity: function contains(address _userAddress) view returns(bool)
func (_IIdentityRegistry *IIdentityRegistrySession) Contains(_userAddress common.Address) (bool, error) {
	return _IIdentityRegistry.Contract.Contains(&_IIdentityRegistry.CallOpts, _userAddress)
}

// Contains is a free data retrieval call binding the contract method 0x5dbe47e8.
//
// Solidity: function contains(address _userAddress) view returns(bool)
func (_IIdentityRegistry *IIdentityRegistryCallerSession) Contains(_userAddress common.Address) (bool, error) {
	return _IIdentityRegistry.Contract.Contains(&_IIdentityRegistry.CallOpts, _userAddress)
}

// Identity is a free data retrieval call binding the contract method 0xf0eb5e54.
//
// Solidity: function identity(address _userAddress) view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCaller) Identity(opts *bind.CallOpts, _userAddress common.Address) (common.Address, error) {
	var out []interface{}
	err := _IIdentityRegistry.contract.Call(opts, &out, "identity", _userAddress)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Identity is a free data retrieval call binding the contract method 0xf0eb5e54.
//
// Solidity: function identity(address _userAddress) view returns(address)
func (_IIdentityRegistry *IIdentityRegistrySession) Identity(_userAddress common.Address) (common.Address, error) {
	return _IIdentityRegistry.Contract.Identity(&_IIdentityRegistry.CallOpts, _userAddress)
}

// Identity is a free data retrieval call binding the contract method 0xf0eb5e54.
//
// Solidity: function identity(address _userAddress) view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCallerSession) Identity(_userAddress common.Address) (common.Address, error) {
	return _IIdentityRegistry.Contract.Identity(&_IIdentityRegistry.CallOpts, _userAddress)
}

// IdentityStorage is a free data retrieval call binding the contract method 0xf11abfd8.
//
// Solidity: function identityStorage() view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCaller) IdentityStorage(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IIdentityRegistry.contract.Call(opts, &out, "identityStorage")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// IdentityStorage is a free data retrieval call binding the contract method 0xf11abfd8.
//
// Solidity: function identityStorage() view returns(address)
func (_IIdentityRegistry *IIdentityRegistrySession) IdentityStorage() (common.Address, error) {
	return _IIdentityRegistry.Contract.IdentityStorage(&_IIdentityRegistry.CallOpts)
}

// IdentityStorage is a free data retrieval call binding the contract method 0xf11abfd8.
//
// Solidity: function identityStorage() view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCallerSession) IdentityStorage() (common.Address, error) {
	return _IIdentityRegistry.Contract.IdentityStorage(&_IIdentityRegistry.CallOpts)
}

// InvestorCountry is a free data retrieval call binding the contract method 0x7e42683b.
//
// Solidity: function investorCountry(address _userAddress) view returns(uint16)
func (_IIdentityRegistry *IIdentityRegistryCaller) InvestorCountry(opts *bind.CallOpts, _userAddress common.Address) (uint16, error) {
	var out []interface{}
	err := _IIdentityRegistry.contract.Call(opts, &out, "investorCountry", _userAddress)

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// InvestorCountry is a free data retrieval call binding the contract method 0x7e42683b.
//
// Solidity: function investorCountry(address _userAddress) view returns(uint16)
func (_IIdentityRegistry *IIdentityRegistrySession) InvestorCountry(_userAddress common.Address) (uint16, error) {
	return _IIdentityRegistry.Contract.InvestorCountry(&_IIdentityRegistry.CallOpts, _userAddress)
}

// InvestorCountry is a free data retrieval call binding the contract method 0x7e42683b.
//
// Solidity: function investorCountry(address _userAddress) view returns(uint16)
func (_IIdentityRegistry *IIdentityRegistryCallerSession) InvestorCountry(_userAddress common.Address) (uint16, error) {
	return _IIdentityRegistry.Contract.InvestorCountry(&_IIdentityRegistry.CallOpts, _userAddress)
}

// IsVerified is a free data retrieval call binding the contract method 0xb9209e33.
//
// Solidity: function isVerified(address _userAddress) view returns(bool)
func (_IIdentityRegistry *IIdentityRegistryCaller) IsVerified(opts *bind.CallOpts, _userAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IIdentityRegistry.contract.Call(opts, &out, "isVerified", _userAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsVerified is a free data retrieval call binding the contract method 0xb9209e33.
//
// Solidity: function isVerified(address _userAddress) view returns(bool)
func (_IIdentityRegistry *IIdentityRegistrySession) IsVerified(_userAddress common.Address) (bool, error) {
	return _IIdentityRegistry.Contract.IsVerified(&_IIdentityRegistry.CallOpts, _userAddress)
}

// IsVerified is a free data retrieval call binding the contract method 0xb9209e33.
//
// Solidity: function isVerified(address _userAddress) view returns(bool)
func (_IIdentityRegistry *IIdentityRegistryCallerSession) IsVerified(_userAddress common.Address) (bool, error) {
	return _IIdentityRegistry.Contract.IsVerified(&_IIdentityRegistry.CallOpts, _userAddress)
}

// IssuersRegistry is a free data retrieval call binding the contract method 0xb4f3fcb7.
//
// Solidity: function issuersRegistry() view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCaller) IssuersRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IIdentityRegistry.contract.Call(opts, &out, "issuersRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// IssuersRegistry is a free data retrieval call binding the contract method 0xb4f3fcb7.
//
// Solidity: function issuersRegistry() view returns(address)
func (_IIdentityRegistry *IIdentityRegistrySession) IssuersRegistry() (common.Address, error) {
	return _IIdentityRegistry.Contract.IssuersRegistry(&_IIdentityRegistry.CallOpts)
}

// IssuersRegistry is a free data retrieval call binding the contract method 0xb4f3fcb7.
//
// Solidity: function issuersRegistry() view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCallerSession) IssuersRegistry() (common.Address, error) {
	return _IIdentityRegistry.Contract.IssuersRegistry(&_IIdentityRegistry.CallOpts)
}

// TopicsRegistry is a free data retrieval call binding the contract method 0x3b3e12f4.
//
// Solidity: function topicsRegistry() view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCaller) TopicsRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IIdentityRegistry.contract.Call(opts, &out, "topicsRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TopicsRegistry is a free data retrieval call binding the contract method 0x3b3e12f4.
//
// Solidity: function topicsRegistry() view returns(address)
func (_IIdentityRegistry *IIdentityRegistrySession) TopicsRegistry() (common.Address, error) {
	return _IIdentityRegistry.Contract.TopicsRegistry(&_IIdentityRegistry.CallOpts)
}

// TopicsRegistry is a free data retrieval call binding the contract method 0x3b3e12f4.
//
// Solidity: function topicsRegistry() view returns(address)
func (_IIdentityRegistry *IIdentityRegistryCallerSession) TopicsRegistry() (common.Address, error) {
	return _IIdentityRegistry.Contract.TopicsRegistry(&_IIdentityRegistry.CallOpts)
}

// BatchRegisterIdentity is a paid mutator transaction binding the contract method 0x653dc9f1.
//
// Solidity: function batchRegisterIdentity(address[] _userAddresses, address[] _identities, uint16[] _countries) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) BatchRegisterIdentity(opts *bind.TransactOpts, _userAddresses []common.Address, _identities []common.Address, _countries []uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "batchRegisterIdentity", _userAddresses, _identities, _countries)
}

// BatchRegisterIdentity is a paid mutator transaction binding the contract method 0x653dc9f1.
//
// Solidity: function batchRegisterIdentity(address[] _userAddresses, address[] _identities, uint16[] _countries) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) BatchRegisterIdentity(_userAddresses []common.Address, _identities []common.Address, _countries []uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.BatchRegisterIdentity(&_IIdentityRegistry.TransactOpts, _userAddresses, _identities, _countries)
}

// BatchRegisterIdentity is a paid mutator transaction binding the contract method 0x653dc9f1.
//
// Solidity: function batchRegisterIdentity(address[] _userAddresses, address[] _identities, uint16[] _countries) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) BatchRegisterIdentity(_userAddresses []common.Address, _identities []common.Address, _countries []uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.BatchRegisterIdentity(&_IIdentityRegistry.TransactOpts, _userAddresses, _identities, _countries)
}

// DeleteIdentity is a paid mutator transaction binding the contract method 0xa8d29d1d.
//
// Solidity: function deleteIdentity(address _userAddress) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) DeleteIdentity(opts *bind.TransactOpts, _userAddress common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "deleteIdentity", _userAddress)
}

// DeleteIdentity is a paid mutator transaction binding the contract method 0xa8d29d1d.
//
// Solidity: function deleteIdentity(address _userAddress) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) DeleteIdentity(_userAddress common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.DeleteIdentity(&_IIdentityRegistry.TransactOpts, _userAddress)
}

// DeleteIdentity is a paid mutator transaction binding the contract method 0xa8d29d1d.
//
// Solidity: function deleteIdentity(address _userAddress) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) DeleteIdentity(_userAddress common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.DeleteIdentity(&_IIdentityRegistry.TransactOpts, _userAddress)
}

// RegisterIdentity is a paid mutator transaction binding the contract method 0x454a03e0.
//
// Solidity: function registerIdentity(address _userAddress, address _identity, uint16 _country) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) RegisterIdentity(opts *bind.TransactOpts, _userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "registerIdentity", _userAddress, _identity, _country)
}

// RegisterIdentity is a paid mutator transaction binding the contract method 0x454a03e0.
//
// Solidity: function registerIdentity(address _userAddress, address _identity, uint16 _country) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) RegisterIdentity(_userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.RegisterIdentity(&_IIdentityRegistry.TransactOpts, _userAddress, _identity, _country)
}

// RegisterIdentity is a paid mutator transaction binding the contract method 0x454a03e0.
//
// Solidity: function registerIdentity(address _userAddress, address _identity, uint16 _country) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) RegisterIdentity(_userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.RegisterIdentity(&_IIdentityRegistry.TransactOpts, _userAddress, _identity, _country)
}

// SetClaimTopicsRegistry is a paid mutator transaction binding the contract method 0x670af6a9.
//
// Solidity: function setClaimTopicsRegistry(address _claimTopicsRegistry) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) SetClaimTopicsRegistry(opts *bind.TransactOpts, _claimTopicsRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "setClaimTopicsRegistry", _claimTopicsRegistry)
}

// SetClaimTopicsRegistry is a paid mutator transaction binding the contract method 0x670af6a9.
//
// Solidity: function setClaimTopicsRegistry(address _claimTopicsRegistry) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) SetClaimTopicsRegistry(_claimTopicsRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.SetClaimTopicsRegistry(&_IIdentityRegistry.TransactOpts, _claimTopicsRegistry)
}

// SetClaimTopicsRegistry is a paid mutator transaction binding the contract method 0x670af6a9.
//
// Solidity: function setClaimTopicsRegistry(address _claimTopicsRegistry) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) SetClaimTopicsRegistry(_claimTopicsRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.SetClaimTopicsRegistry(&_IIdentityRegistry.TransactOpts, _claimTopicsRegistry)
}

// SetIdentityRegistryStorage is a paid mutator transaction binding the contract method 0x26d941ae.
//
// Solidity: function setIdentityRegistryStorage(address _identityRegistryStorage) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) SetIdentityRegistryStorage(opts *bind.TransactOpts, _identityRegistryStorage common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "setIdentityRegistryStorage", _identityRegistryStorage)
}

// SetIdentityRegistryStorage is a paid mutator transaction binding the contract method 0x26d941ae.
//
// Solidity: function setIdentityRegistryStorage(address _identityRegistryStorage) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) SetIdentityRegistryStorage(_identityRegistryStorage common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.SetIdentityRegistryStorage(&_IIdentityRegistry.TransactOpts, _identityRegistryStorage)
}

// SetIdentityRegistryStorage is a paid mutator transaction binding the contract method 0x26d941ae.
//
// Solidity: function setIdentityRegistryStorage(address _identityRegistryStorage) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) SetIdentityRegistryStorage(_identityRegistryStorage common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.SetIdentityRegistryStorage(&_IIdentityRegistry.TransactOpts, _identityRegistryStorage)
}

// SetTrustedIssuersRegistry is a paid mutator transaction binding the contract method 0xe744d789.
//
// Solidity: function setTrustedIssuersRegistry(address _trustedIssuersRegistry) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) SetTrustedIssuersRegistry(opts *bind.TransactOpts, _trustedIssuersRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "setTrustedIssuersRegistry", _trustedIssuersRegistry)
}

// SetTrustedIssuersRegistry is a paid mutator transaction binding the contract method 0xe744d789.
//
// Solidity: function setTrustedIssuersRegistry(address _trustedIssuersRegistry) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) SetTrustedIssuersRegistry(_trustedIssuersRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.SetTrustedIssuersRegistry(&_IIdentityRegistry.TransactOpts, _trustedIssuersRegistry)
}

// SetTrustedIssuersRegistry is a paid mutator transaction binding the contract method 0xe744d789.
//
// Solidity: function setTrustedIssuersRegistry(address _trustedIssuersRegistry) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) SetTrustedIssuersRegistry(_trustedIssuersRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.SetTrustedIssuersRegistry(&_IIdentityRegistry.TransactOpts, _trustedIssuersRegistry)
}

// UpdateCountry is a paid mutator transaction binding the contract method 0x3b239a7f.
//
// Solidity: function updateCountry(address _userAddress, uint16 _country) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) UpdateCountry(opts *bind.TransactOpts, _userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "updateCountry", _userAddress, _country)
}

// UpdateCountry is a paid mutator transaction binding the contract method 0x3b239a7f.
//
// Solidity: function updateCountry(address _userAddress, uint16 _country) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) UpdateCountry(_userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.UpdateCountry(&_IIdentityRegistry.TransactOpts, _userAddress, _country)
}

// UpdateCountry is a paid mutator transaction binding the contract method 0x3b239a7f.
//
// Solidity: function updateCountry(address _userAddress, uint16 _country) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) UpdateCountry(_userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.UpdateCountry(&_IIdentityRegistry.TransactOpts, _userAddress, _country)
}

// UpdateIdentity is a paid mutator transaction binding the contract method 0x8e098ca1.
//
// Solidity: function updateIdentity(address _userAddress, address _identity) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactor) UpdateIdentity(opts *bind.TransactOpts, _userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.contract.Transact(opts, "updateIdentity", _userAddress, _identity)
}

// UpdateIdentity is a paid mutator transaction binding the contract method 0x8e098ca1.
//
// Solidity: function updateIdentity(address _userAddress, address _identity) returns()
func (_IIdentityRegistry *IIdentityRegistrySession) UpdateIdentity(_userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.UpdateIdentity(&_IIdentityRegistry.TransactOpts, _userAddress, _identity)
}

// UpdateIdentity is a paid mutator transaction binding the contract method 0x8e098ca1.
//
// Solidity: function updateIdentity(address _userAddress, address _identity) returns()
func (_IIdentityRegistry *IIdentityRegistryTransactorSession) UpdateIdentity(_userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _IIdentityRegistry.Contract.UpdateIdentity(&_IIdentityRegistry.TransactOpts, _userAddress, _identity)
}

// IIdentityRegistryClaimTopicsRegistrySetIterator is returned from FilterClaimTopicsRegistrySet and is used to iterate over the raw logs and unpacked data for ClaimTopicsRegistrySet events raised by the IIdentityRegistry contract.
type IIdentityRegistryClaimTopicsRegistrySetIterator struct {
	Event *IIdentityRegistryClaimTopicsRegistrySet // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryClaimTopicsRegistrySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryClaimTopicsRegistrySet)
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
		it.Event = new(IIdentityRegistryClaimTopicsRegistrySet)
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
func (it *IIdentityRegistryClaimTopicsRegistrySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryClaimTopicsRegistrySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryClaimTopicsRegistrySet represents a ClaimTopicsRegistrySet event raised by the IIdentityRegistry contract.
type IIdentityRegistryClaimTopicsRegistrySet struct {
	ClaimTopicsRegistry common.Address
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterClaimTopicsRegistrySet is a free log retrieval operation binding the contract event 0x7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d0.
//
// Solidity: event ClaimTopicsRegistrySet(address indexed claimTopicsRegistry)
func (_IIdentityRegistry *IIdentityRegistryFilterer) FilterClaimTopicsRegistrySet(opts *bind.FilterOpts, claimTopicsRegistry []common.Address) (*IIdentityRegistryClaimTopicsRegistrySetIterator, error) {

	var claimTopicsRegistryRule []interface{}
	for _, claimTopicsRegistryItem := range claimTopicsRegistry {
		claimTopicsRegistryRule = append(claimTopicsRegistryRule, claimTopicsRegistryItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.FilterLogs(opts, "ClaimTopicsRegistrySet", claimTopicsRegistryRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryClaimTopicsRegistrySetIterator{contract: _IIdentityRegistry.contract, event: "ClaimTopicsRegistrySet", logs: logs, sub: sub}, nil
}

// WatchClaimTopicsRegistrySet is a free log subscription operation binding the contract event 0x7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d0.
//
// Solidity: event ClaimTopicsRegistrySet(address indexed claimTopicsRegistry)
func (_IIdentityRegistry *IIdentityRegistryFilterer) WatchClaimTopicsRegistrySet(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryClaimTopicsRegistrySet, claimTopicsRegistry []common.Address) (event.Subscription, error) {

	var claimTopicsRegistryRule []interface{}
	for _, claimTopicsRegistryItem := range claimTopicsRegistry {
		claimTopicsRegistryRule = append(claimTopicsRegistryRule, claimTopicsRegistryItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.WatchLogs(opts, "ClaimTopicsRegistrySet", claimTopicsRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryClaimTopicsRegistrySet)
				if err := _IIdentityRegistry.contract.UnpackLog(event, "ClaimTopicsRegistrySet", log); err != nil {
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

// ParseClaimTopicsRegistrySet is a log parse operation binding the contract event 0x7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d0.
//
// Solidity: event ClaimTopicsRegistrySet(address indexed claimTopicsRegistry)
func (_IIdentityRegistry *IIdentityRegistryFilterer) ParseClaimTopicsRegistrySet(log types.Log) (*IIdentityRegistryClaimTopicsRegistrySet, error) {
	event := new(IIdentityRegistryClaimTopicsRegistrySet)
	if err := _IIdentityRegistry.contract.UnpackLog(event, "ClaimTopicsRegistrySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryCountryUpdatedIterator is returned from FilterCountryUpdated and is used to iterate over the raw logs and unpacked data for CountryUpdated events raised by the IIdentityRegistry contract.
type IIdentityRegistryCountryUpdatedIterator struct {
	Event *IIdentityRegistryCountryUpdated // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryCountryUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryCountryUpdated)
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
		it.Event = new(IIdentityRegistryCountryUpdated)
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
func (it *IIdentityRegistryCountryUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryCountryUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryCountryUpdated represents a CountryUpdated event raised by the IIdentityRegistry contract.
type IIdentityRegistryCountryUpdated struct {
	InvestorAddress common.Address
	Country         uint16
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterCountryUpdated is a free log retrieval operation binding the contract event 0x04ed3b726495c2dca1ff1215d9ca54e1a4030abb5e82b0f6ce55702416cee853.
//
// Solidity: event CountryUpdated(address indexed investorAddress, uint16 indexed country)
func (_IIdentityRegistry *IIdentityRegistryFilterer) FilterCountryUpdated(opts *bind.FilterOpts, investorAddress []common.Address, country []uint16) (*IIdentityRegistryCountryUpdatedIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var countryRule []interface{}
	for _, countryItem := range country {
		countryRule = append(countryRule, countryItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.FilterLogs(opts, "CountryUpdated", investorAddressRule, countryRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryCountryUpdatedIterator{contract: _IIdentityRegistry.contract, event: "CountryUpdated", logs: logs, sub: sub}, nil
}

// WatchCountryUpdated is a free log subscription operation binding the contract event 0x04ed3b726495c2dca1ff1215d9ca54e1a4030abb5e82b0f6ce55702416cee853.
//
// Solidity: event CountryUpdated(address indexed investorAddress, uint16 indexed country)
func (_IIdentityRegistry *IIdentityRegistryFilterer) WatchCountryUpdated(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryCountryUpdated, investorAddress []common.Address, country []uint16) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var countryRule []interface{}
	for _, countryItem := range country {
		countryRule = append(countryRule, countryItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.WatchLogs(opts, "CountryUpdated", investorAddressRule, countryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryCountryUpdated)
				if err := _IIdentityRegistry.contract.UnpackLog(event, "CountryUpdated", log); err != nil {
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

// ParseCountryUpdated is a log parse operation binding the contract event 0x04ed3b726495c2dca1ff1215d9ca54e1a4030abb5e82b0f6ce55702416cee853.
//
// Solidity: event CountryUpdated(address indexed investorAddress, uint16 indexed country)
func (_IIdentityRegistry *IIdentityRegistryFilterer) ParseCountryUpdated(log types.Log) (*IIdentityRegistryCountryUpdated, error) {
	event := new(IIdentityRegistryCountryUpdated)
	if err := _IIdentityRegistry.contract.UnpackLog(event, "CountryUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryIdentityRegisteredIterator is returned from FilterIdentityRegistered and is used to iterate over the raw logs and unpacked data for IdentityRegistered events raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityRegisteredIterator struct {
	Event *IIdentityRegistryIdentityRegistered // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryIdentityRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryIdentityRegistered)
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
		it.Event = new(IIdentityRegistryIdentityRegistered)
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
func (it *IIdentityRegistryIdentityRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryIdentityRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryIdentityRegistered represents a IdentityRegistered event raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityRegistered struct {
	InvestorAddress common.Address
	Identity        common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityRegistered is a free log retrieval operation binding the contract event 0x6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af19.
//
// Solidity: event IdentityRegistered(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) FilterIdentityRegistered(opts *bind.FilterOpts, investorAddress []common.Address, identity []common.Address) (*IIdentityRegistryIdentityRegisteredIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.FilterLogs(opts, "IdentityRegistered", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryIdentityRegisteredIterator{contract: _IIdentityRegistry.contract, event: "IdentityRegistered", logs: logs, sub: sub}, nil
}

// WatchIdentityRegistered is a free log subscription operation binding the contract event 0x6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af19.
//
// Solidity: event IdentityRegistered(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) WatchIdentityRegistered(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryIdentityRegistered, investorAddress []common.Address, identity []common.Address) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.WatchLogs(opts, "IdentityRegistered", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryIdentityRegistered)
				if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityRegistered", log); err != nil {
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

// ParseIdentityRegistered is a log parse operation binding the contract event 0x6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af19.
//
// Solidity: event IdentityRegistered(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) ParseIdentityRegistered(log types.Log) (*IIdentityRegistryIdentityRegistered, error) {
	event := new(IIdentityRegistryIdentityRegistered)
	if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryIdentityRemovedIterator is returned from FilterIdentityRemoved and is used to iterate over the raw logs and unpacked data for IdentityRemoved events raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityRemovedIterator struct {
	Event *IIdentityRegistryIdentityRemoved // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryIdentityRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryIdentityRemoved)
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
		it.Event = new(IIdentityRegistryIdentityRemoved)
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
func (it *IIdentityRegistryIdentityRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryIdentityRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryIdentityRemoved represents a IdentityRemoved event raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityRemoved struct {
	InvestorAddress common.Address
	Identity        common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityRemoved is a free log retrieval operation binding the contract event 0x59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f327.
//
// Solidity: event IdentityRemoved(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) FilterIdentityRemoved(opts *bind.FilterOpts, investorAddress []common.Address, identity []common.Address) (*IIdentityRegistryIdentityRemovedIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.FilterLogs(opts, "IdentityRemoved", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryIdentityRemovedIterator{contract: _IIdentityRegistry.contract, event: "IdentityRemoved", logs: logs, sub: sub}, nil
}

// WatchIdentityRemoved is a free log subscription operation binding the contract event 0x59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f327.
//
// Solidity: event IdentityRemoved(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) WatchIdentityRemoved(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryIdentityRemoved, investorAddress []common.Address, identity []common.Address) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.WatchLogs(opts, "IdentityRemoved", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryIdentityRemoved)
				if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityRemoved", log); err != nil {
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

// ParseIdentityRemoved is a log parse operation binding the contract event 0x59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f327.
//
// Solidity: event IdentityRemoved(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) ParseIdentityRemoved(log types.Log) (*IIdentityRegistryIdentityRemoved, error) {
	event := new(IIdentityRegistryIdentityRemoved)
	if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryIdentityStorageSetIterator is returned from FilterIdentityStorageSet and is used to iterate over the raw logs and unpacked data for IdentityStorageSet events raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityStorageSetIterator struct {
	Event *IIdentityRegistryIdentityStorageSet // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryIdentityStorageSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryIdentityStorageSet)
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
		it.Event = new(IIdentityRegistryIdentityStorageSet)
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
func (it *IIdentityRegistryIdentityStorageSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryIdentityStorageSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryIdentityStorageSet represents a IdentityStorageSet event raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityStorageSet struct {
	IdentityStorage common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityStorageSet is a free log retrieval operation binding the contract event 0x2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c.
//
// Solidity: event IdentityStorageSet(address indexed identityStorage)
func (_IIdentityRegistry *IIdentityRegistryFilterer) FilterIdentityStorageSet(opts *bind.FilterOpts, identityStorage []common.Address) (*IIdentityRegistryIdentityStorageSetIterator, error) {

	var identityStorageRule []interface{}
	for _, identityStorageItem := range identityStorage {
		identityStorageRule = append(identityStorageRule, identityStorageItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.FilterLogs(opts, "IdentityStorageSet", identityStorageRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryIdentityStorageSetIterator{contract: _IIdentityRegistry.contract, event: "IdentityStorageSet", logs: logs, sub: sub}, nil
}

// WatchIdentityStorageSet is a free log subscription operation binding the contract event 0x2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c.
//
// Solidity: event IdentityStorageSet(address indexed identityStorage)
func (_IIdentityRegistry *IIdentityRegistryFilterer) WatchIdentityStorageSet(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryIdentityStorageSet, identityStorage []common.Address) (event.Subscription, error) {

	var identityStorageRule []interface{}
	for _, identityStorageItem := range identityStorage {
		identityStorageRule = append(identityStorageRule, identityStorageItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.WatchLogs(opts, "IdentityStorageSet", identityStorageRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryIdentityStorageSet)
				if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityStorageSet", log); err != nil {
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

// ParseIdentityStorageSet is a log parse operation binding the contract event 0x2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c.
//
// Solidity: event IdentityStorageSet(address indexed identityStorage)
func (_IIdentityRegistry *IIdentityRegistryFilterer) ParseIdentityStorageSet(log types.Log) (*IIdentityRegistryIdentityStorageSet, error) {
	event := new(IIdentityRegistryIdentityStorageSet)
	if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityStorageSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryIdentityUpdatedIterator is returned from FilterIdentityUpdated and is used to iterate over the raw logs and unpacked data for IdentityUpdated events raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityUpdatedIterator struct {
	Event *IIdentityRegistryIdentityUpdated // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryIdentityUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryIdentityUpdated)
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
		it.Event = new(IIdentityRegistryIdentityUpdated)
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
func (it *IIdentityRegistryIdentityUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryIdentityUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryIdentityUpdated represents a IdentityUpdated event raised by the IIdentityRegistry contract.
type IIdentityRegistryIdentityUpdated struct {
	OldIdentity common.Address
	NewIdentity common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterIdentityUpdated is a free log retrieval operation binding the contract event 0xe98082932c8056a0f514da9104e4a66bc2cbaef102ad59d90c4b24220ebf6010.
//
// Solidity: event IdentityUpdated(address indexed oldIdentity, address indexed newIdentity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) FilterIdentityUpdated(opts *bind.FilterOpts, oldIdentity []common.Address, newIdentity []common.Address) (*IIdentityRegistryIdentityUpdatedIterator, error) {

	var oldIdentityRule []interface{}
	for _, oldIdentityItem := range oldIdentity {
		oldIdentityRule = append(oldIdentityRule, oldIdentityItem)
	}
	var newIdentityRule []interface{}
	for _, newIdentityItem := range newIdentity {
		newIdentityRule = append(newIdentityRule, newIdentityItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.FilterLogs(opts, "IdentityUpdated", oldIdentityRule, newIdentityRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryIdentityUpdatedIterator{contract: _IIdentityRegistry.contract, event: "IdentityUpdated", logs: logs, sub: sub}, nil
}

// WatchIdentityUpdated is a free log subscription operation binding the contract event 0xe98082932c8056a0f514da9104e4a66bc2cbaef102ad59d90c4b24220ebf6010.
//
// Solidity: event IdentityUpdated(address indexed oldIdentity, address indexed newIdentity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) WatchIdentityUpdated(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryIdentityUpdated, oldIdentity []common.Address, newIdentity []common.Address) (event.Subscription, error) {

	var oldIdentityRule []interface{}
	for _, oldIdentityItem := range oldIdentity {
		oldIdentityRule = append(oldIdentityRule, oldIdentityItem)
	}
	var newIdentityRule []interface{}
	for _, newIdentityItem := range newIdentity {
		newIdentityRule = append(newIdentityRule, newIdentityItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.WatchLogs(opts, "IdentityUpdated", oldIdentityRule, newIdentityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryIdentityUpdated)
				if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityUpdated", log); err != nil {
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

// ParseIdentityUpdated is a log parse operation binding the contract event 0xe98082932c8056a0f514da9104e4a66bc2cbaef102ad59d90c4b24220ebf6010.
//
// Solidity: event IdentityUpdated(address indexed oldIdentity, address indexed newIdentity)
func (_IIdentityRegistry *IIdentityRegistryFilterer) ParseIdentityUpdated(log types.Log) (*IIdentityRegistryIdentityUpdated, error) {
	event := new(IIdentityRegistryIdentityUpdated)
	if err := _IIdentityRegistry.contract.UnpackLog(event, "IdentityUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryTrustedIssuersRegistrySetIterator is returned from FilterTrustedIssuersRegistrySet and is used to iterate over the raw logs and unpacked data for TrustedIssuersRegistrySet events raised by the IIdentityRegistry contract.
type IIdentityRegistryTrustedIssuersRegistrySetIterator struct {
	Event *IIdentityRegistryTrustedIssuersRegistrySet // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryTrustedIssuersRegistrySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryTrustedIssuersRegistrySet)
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
		it.Event = new(IIdentityRegistryTrustedIssuersRegistrySet)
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
func (it *IIdentityRegistryTrustedIssuersRegistrySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryTrustedIssuersRegistrySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryTrustedIssuersRegistrySet represents a TrustedIssuersRegistrySet event raised by the IIdentityRegistry contract.
type IIdentityRegistryTrustedIssuersRegistrySet struct {
	TrustedIssuersRegistry common.Address
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterTrustedIssuersRegistrySet is a free log retrieval operation binding the contract event 0x1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde0.
//
// Solidity: event TrustedIssuersRegistrySet(address indexed trustedIssuersRegistry)
func (_IIdentityRegistry *IIdentityRegistryFilterer) FilterTrustedIssuersRegistrySet(opts *bind.FilterOpts, trustedIssuersRegistry []common.Address) (*IIdentityRegistryTrustedIssuersRegistrySetIterator, error) {

	var trustedIssuersRegistryRule []interface{}
	for _, trustedIssuersRegistryItem := range trustedIssuersRegistry {
		trustedIssuersRegistryRule = append(trustedIssuersRegistryRule, trustedIssuersRegistryItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.FilterLogs(opts, "TrustedIssuersRegistrySet", trustedIssuersRegistryRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryTrustedIssuersRegistrySetIterator{contract: _IIdentityRegistry.contract, event: "TrustedIssuersRegistrySet", logs: logs, sub: sub}, nil
}

// WatchTrustedIssuersRegistrySet is a free log subscription operation binding the contract event 0x1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde0.
//
// Solidity: event TrustedIssuersRegistrySet(address indexed trustedIssuersRegistry)
func (_IIdentityRegistry *IIdentityRegistryFilterer) WatchTrustedIssuersRegistrySet(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryTrustedIssuersRegistrySet, trustedIssuersRegistry []common.Address) (event.Subscription, error) {

	var trustedIssuersRegistryRule []interface{}
	for _, trustedIssuersRegistryItem := range trustedIssuersRegistry {
		trustedIssuersRegistryRule = append(trustedIssuersRegistryRule, trustedIssuersRegistryItem)
	}

	logs, sub, err := _IIdentityRegistry.contract.WatchLogs(opts, "TrustedIssuersRegistrySet", trustedIssuersRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryTrustedIssuersRegistrySet)
				if err := _IIdentityRegistry.contract.UnpackLog(event, "TrustedIssuersRegistrySet", log); err != nil {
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

// ParseTrustedIssuersRegistrySet is a log parse operation binding the contract event 0x1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde0.
//
// Solidity: event TrustedIssuersRegistrySet(address indexed trustedIssuersRegistry)
func (_IIdentityRegistry *IIdentityRegistryFilterer) ParseTrustedIssuersRegistrySet(log types.Log) (*IIdentityRegistryTrustedIssuersRegistrySet, error) {
	event := new(IIdentityRegistryTrustedIssuersRegistrySet)
	if err := _IIdentityRegistry.contract.UnpackLog(event, "TrustedIssuersRegistrySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
