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

// ITREXImplementationAuthorityTREXContracts is an auto generated low-level Go binding around an user-defined struct.
type ITREXImplementationAuthorityTREXContracts struct {
	TokenImplementation common.Address
	CtrImplementation   common.Address
	IrImplementation    common.Address
	IrsImplementation   common.Address
	TirImplementation   common.Address
	McImplementation    common.Address
}

// ITREXImplementationAuthorityVersion is an auto generated low-level Go binding around an user-defined struct.
type ITREXImplementationAuthorityVersion struct {
	Major uint8
	Minor uint8
	Patch uint8
}

// ITREXImplementationAuthorityMetaData contains all meta data concerning the ITREXImplementationAuthority contract.
var ITREXImplementationAuthorityMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"iaFactory\",\"type\":\"address\"}],\"name\":\"IAFactorySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_newImplementationAuthority\",\"type\":\"address\"}],\"name\":\"ImplementationAuthorityChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"referenceStatus\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"trexFactory\",\"type\":\"address\"}],\"name\":\"ImplementationAuthoritySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"trexFactory\",\"type\":\"address\"}],\"name\":\"TREXFactorySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"indexed\":true,\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"version\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ctrImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irsImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tirImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"mcImplementation\",\"type\":\"address\"}],\"indexed\":true,\"internalType\":\"structITREXImplementationAuthority.TREXContracts\",\"name\":\"trex\",\"type\":\"tuple\"}],\"name\":\"TREXVersionAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"indexed\":true,\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"version\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ctrImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irsImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tirImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"mcImplementation\",\"type\":\"address\"}],\"indexed\":true,\"internalType\":\"structITREXImplementationAuthority.TREXContracts\",\"name\":\"trex\",\"type\":\"tuple\"}],\"name\":\"TREXVersionFetched\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"indexed\":true,\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"version\",\"type\":\"tuple\"}],\"name\":\"VersionUpdated\",\"type\":\"event\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"_version\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ctrImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irsImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tirImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"mcImplementation\",\"type\":\"address\"}],\"internalType\":\"structITREXImplementationAuthority.TREXContracts\",\"name\":\"_trex\",\"type\":\"tuple\"}],\"name\":\"addAndUseTREXVersion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"_version\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ctrImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irsImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tirImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"mcImplementation\",\"type\":\"address\"}],\"internalType\":\"structITREXImplementationAuthority.TREXContracts\",\"name\":\"_trex\",\"type\":\"tuple\"}],\"name\":\"addTREXVersion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_newImplementationAuthority\",\"type\":\"address\"}],\"name\":\"changeImplementationAuthority\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"_version\",\"type\":\"tuple\"}],\"name\":\"fetchVersion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCTRImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"_version\",\"type\":\"tuple\"}],\"name\":\"getContracts\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ctrImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"irsImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tirImplementation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"mcImplementation\",\"type\":\"address\"}],\"internalType\":\"structITREXImplementationAuthority.TREXContracts\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentVersion\",\"outputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getIRImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getIRSImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMCImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReferenceContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTIRImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTREXFactory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isReferenceContract\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"iaFactory\",\"type\":\"address\"}],\"name\":\"setIAFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"trexFactory\",\"type\":\"address\"}],\"name\":\"setTREXFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"major\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minor\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"patch\",\"type\":\"uint8\"}],\"internalType\":\"structITREXImplementationAuthority.Version\",\"name\":\"_version\",\"type\":\"tuple\"}],\"name\":\"useTREXVersion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ITREXImplementationAuthorityABI is the input ABI used to generate the binding from.
// Deprecated: Use ITREXImplementationAuthorityMetaData.ABI instead.
var ITREXImplementationAuthorityABI = ITREXImplementationAuthorityMetaData.ABI

// ITREXImplementationAuthority is an auto generated Go binding around an Ethereum contract.
type ITREXImplementationAuthority struct {
	ITREXImplementationAuthorityCaller     // Read-only binding to the contract
	ITREXImplementationAuthorityTransactor // Write-only binding to the contract
	ITREXImplementationAuthorityFilterer   // Log filterer for contract events
}

// ITREXImplementationAuthorityCaller is an auto generated read-only Go binding around an Ethereum contract.
type ITREXImplementationAuthorityCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITREXImplementationAuthorityTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ITREXImplementationAuthorityTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITREXImplementationAuthorityFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ITREXImplementationAuthorityFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITREXImplementationAuthoritySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ITREXImplementationAuthoritySession struct {
	Contract     *ITREXImplementationAuthority // Generic contract binding to set the session for
	CallOpts     bind.CallOpts                 // Call options to use throughout this session
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// ITREXImplementationAuthorityCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ITREXImplementationAuthorityCallerSession struct {
	Contract *ITREXImplementationAuthorityCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                       // Call options to use throughout this session
}

// ITREXImplementationAuthorityTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ITREXImplementationAuthorityTransactorSession struct {
	Contract     *ITREXImplementationAuthorityTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                       // Transaction auth options to use throughout this session
}

// ITREXImplementationAuthorityRaw is an auto generated low-level Go binding around an Ethereum contract.
type ITREXImplementationAuthorityRaw struct {
	Contract *ITREXImplementationAuthority // Generic contract binding to access the raw methods on
}

// ITREXImplementationAuthorityCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ITREXImplementationAuthorityCallerRaw struct {
	Contract *ITREXImplementationAuthorityCaller // Generic read-only contract binding to access the raw methods on
}

// ITREXImplementationAuthorityTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ITREXImplementationAuthorityTransactorRaw struct {
	Contract *ITREXImplementationAuthorityTransactor // Generic write-only contract binding to access the raw methods on
}

// NewITREXImplementationAuthority creates a new instance of ITREXImplementationAuthority, bound to a specific deployed contract.
func NewITREXImplementationAuthority(address common.Address, backend bind.ContractBackend) (*ITREXImplementationAuthority, error) {
	contract, err := bindITREXImplementationAuthority(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthority{ITREXImplementationAuthorityCaller: ITREXImplementationAuthorityCaller{contract: contract}, ITREXImplementationAuthorityTransactor: ITREXImplementationAuthorityTransactor{contract: contract}, ITREXImplementationAuthorityFilterer: ITREXImplementationAuthorityFilterer{contract: contract}}, nil
}

// NewITREXImplementationAuthorityCaller creates a new read-only instance of ITREXImplementationAuthority, bound to a specific deployed contract.
func NewITREXImplementationAuthorityCaller(address common.Address, caller bind.ContractCaller) (*ITREXImplementationAuthorityCaller, error) {
	contract, err := bindITREXImplementationAuthority(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityCaller{contract: contract}, nil
}

// NewITREXImplementationAuthorityTransactor creates a new write-only instance of ITREXImplementationAuthority, bound to a specific deployed contract.
func NewITREXImplementationAuthorityTransactor(address common.Address, transactor bind.ContractTransactor) (*ITREXImplementationAuthorityTransactor, error) {
	contract, err := bindITREXImplementationAuthority(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityTransactor{contract: contract}, nil
}

// NewITREXImplementationAuthorityFilterer creates a new log filterer instance of ITREXImplementationAuthority, bound to a specific deployed contract.
func NewITREXImplementationAuthorityFilterer(address common.Address, filterer bind.ContractFilterer) (*ITREXImplementationAuthorityFilterer, error) {
	contract, err := bindITREXImplementationAuthority(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityFilterer{contract: contract}, nil
}

// bindITREXImplementationAuthority binds a generic wrapper to an already deployed contract.
func bindITREXImplementationAuthority(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ITREXImplementationAuthorityMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ITREXImplementationAuthority.Contract.ITREXImplementationAuthorityCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.ITREXImplementationAuthorityTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.ITREXImplementationAuthorityTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ITREXImplementationAuthority.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.contract.Transact(opts, method, params...)
}

// GetCTRImplementation is a free data retrieval call binding the contract method 0x6ff6e83f.
//
// Solidity: function getCTRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetCTRImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getCTRImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetCTRImplementation is a free data retrieval call binding the contract method 0x6ff6e83f.
//
// Solidity: function getCTRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetCTRImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetCTRImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetCTRImplementation is a free data retrieval call binding the contract method 0x6ff6e83f.
//
// Solidity: function getCTRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetCTRImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetCTRImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetContracts is a free data retrieval call binding the contract method 0xafce4bea.
//
// Solidity: function getContracts((uint8,uint8,uint8) _version) view returns((address,address,address,address,address,address))
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetContracts(opts *bind.CallOpts, _version ITREXImplementationAuthorityVersion) (ITREXImplementationAuthorityTREXContracts, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getContracts", _version)

	if err != nil {
		return *new(ITREXImplementationAuthorityTREXContracts), err
	}

	out0 := *abi.ConvertType(out[0], new(ITREXImplementationAuthorityTREXContracts)).(*ITREXImplementationAuthorityTREXContracts)

	return out0, err

}

// GetContracts is a free data retrieval call binding the contract method 0xafce4bea.
//
// Solidity: function getContracts((uint8,uint8,uint8) _version) view returns((address,address,address,address,address,address))
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetContracts(_version ITREXImplementationAuthorityVersion) (ITREXImplementationAuthorityTREXContracts, error) {
	return _ITREXImplementationAuthority.Contract.GetContracts(&_ITREXImplementationAuthority.CallOpts, _version)
}

// GetContracts is a free data retrieval call binding the contract method 0xafce4bea.
//
// Solidity: function getContracts((uint8,uint8,uint8) _version) view returns((address,address,address,address,address,address))
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetContracts(_version ITREXImplementationAuthorityVersion) (ITREXImplementationAuthorityTREXContracts, error) {
	return _ITREXImplementationAuthority.Contract.GetContracts(&_ITREXImplementationAuthority.CallOpts, _version)
}

// GetCurrentVersion is a free data retrieval call binding the contract method 0xfabec44a.
//
// Solidity: function getCurrentVersion() view returns((uint8,uint8,uint8))
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetCurrentVersion(opts *bind.CallOpts) (ITREXImplementationAuthorityVersion, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getCurrentVersion")

	if err != nil {
		return *new(ITREXImplementationAuthorityVersion), err
	}

	out0 := *abi.ConvertType(out[0], new(ITREXImplementationAuthorityVersion)).(*ITREXImplementationAuthorityVersion)

	return out0, err

}

// GetCurrentVersion is a free data retrieval call binding the contract method 0xfabec44a.
//
// Solidity: function getCurrentVersion() view returns((uint8,uint8,uint8))
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetCurrentVersion() (ITREXImplementationAuthorityVersion, error) {
	return _ITREXImplementationAuthority.Contract.GetCurrentVersion(&_ITREXImplementationAuthority.CallOpts)
}

// GetCurrentVersion is a free data retrieval call binding the contract method 0xfabec44a.
//
// Solidity: function getCurrentVersion() view returns((uint8,uint8,uint8))
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetCurrentVersion() (ITREXImplementationAuthorityVersion, error) {
	return _ITREXImplementationAuthority.Contract.GetCurrentVersion(&_ITREXImplementationAuthority.CallOpts)
}

// GetIRImplementation is a free data retrieval call binding the contract method 0x1ee9ce8b.
//
// Solidity: function getIRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetIRImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getIRImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetIRImplementation is a free data retrieval call binding the contract method 0x1ee9ce8b.
//
// Solidity: function getIRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetIRImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetIRImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetIRImplementation is a free data retrieval call binding the contract method 0x1ee9ce8b.
//
// Solidity: function getIRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetIRImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetIRImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetIRSImplementation is a free data retrieval call binding the contract method 0x9e3e7bb9.
//
// Solidity: function getIRSImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetIRSImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getIRSImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetIRSImplementation is a free data retrieval call binding the contract method 0x9e3e7bb9.
//
// Solidity: function getIRSImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetIRSImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetIRSImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetIRSImplementation is a free data retrieval call binding the contract method 0x9e3e7bb9.
//
// Solidity: function getIRSImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetIRSImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetIRSImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetMCImplementation is a free data retrieval call binding the contract method 0x61f89825.
//
// Solidity: function getMCImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetMCImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getMCImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetMCImplementation is a free data retrieval call binding the contract method 0x61f89825.
//
// Solidity: function getMCImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetMCImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetMCImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetMCImplementation is a free data retrieval call binding the contract method 0x61f89825.
//
// Solidity: function getMCImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetMCImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetMCImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetReferenceContract is a free data retrieval call binding the contract method 0xcd24be22.
//
// Solidity: function getReferenceContract() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetReferenceContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getReferenceContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetReferenceContract is a free data retrieval call binding the contract method 0xcd24be22.
//
// Solidity: function getReferenceContract() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetReferenceContract() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetReferenceContract(&_ITREXImplementationAuthority.CallOpts)
}

// GetReferenceContract is a free data retrieval call binding the contract method 0xcd24be22.
//
// Solidity: function getReferenceContract() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetReferenceContract() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetReferenceContract(&_ITREXImplementationAuthority.CallOpts)
}

// GetTIRImplementation is a free data retrieval call binding the contract method 0xfedcc052.
//
// Solidity: function getTIRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetTIRImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getTIRImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTIRImplementation is a free data retrieval call binding the contract method 0xfedcc052.
//
// Solidity: function getTIRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetTIRImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetTIRImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetTIRImplementation is a free data retrieval call binding the contract method 0xfedcc052.
//
// Solidity: function getTIRImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetTIRImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetTIRImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetTREXFactory is a free data retrieval call binding the contract method 0x2c5d4f8e.
//
// Solidity: function getTREXFactory() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetTREXFactory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getTREXFactory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTREXFactory is a free data retrieval call binding the contract method 0x2c5d4f8e.
//
// Solidity: function getTREXFactory() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetTREXFactory() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetTREXFactory(&_ITREXImplementationAuthority.CallOpts)
}

// GetTREXFactory is a free data retrieval call binding the contract method 0x2c5d4f8e.
//
// Solidity: function getTREXFactory() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetTREXFactory() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetTREXFactory(&_ITREXImplementationAuthority.CallOpts)
}

// GetTokenImplementation is a free data retrieval call binding the contract method 0x709bc7f3.
//
// Solidity: function getTokenImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) GetTokenImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "getTokenImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTokenImplementation is a free data retrieval call binding the contract method 0x709bc7f3.
//
// Solidity: function getTokenImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) GetTokenImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetTokenImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// GetTokenImplementation is a free data retrieval call binding the contract method 0x709bc7f3.
//
// Solidity: function getTokenImplementation() view returns(address)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) GetTokenImplementation() (common.Address, error) {
	return _ITREXImplementationAuthority.Contract.GetTokenImplementation(&_ITREXImplementationAuthority.CallOpts)
}

// IsReferenceContract is a free data retrieval call binding the contract method 0x1320a65a.
//
// Solidity: function isReferenceContract() view returns(bool)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCaller) IsReferenceContract(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _ITREXImplementationAuthority.contract.Call(opts, &out, "isReferenceContract")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsReferenceContract is a free data retrieval call binding the contract method 0x1320a65a.
//
// Solidity: function isReferenceContract() view returns(bool)
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) IsReferenceContract() (bool, error) {
	return _ITREXImplementationAuthority.Contract.IsReferenceContract(&_ITREXImplementationAuthority.CallOpts)
}

// IsReferenceContract is a free data retrieval call binding the contract method 0x1320a65a.
//
// Solidity: function isReferenceContract() view returns(bool)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityCallerSession) IsReferenceContract() (bool, error) {
	return _ITREXImplementationAuthority.Contract.IsReferenceContract(&_ITREXImplementationAuthority.CallOpts)
}

// AddAndUseTREXVersion is a paid mutator transaction binding the contract method 0x71673bd0.
//
// Solidity: function addAndUseTREXVersion((uint8,uint8,uint8) _version, (address,address,address,address,address,address) _trex) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactor) AddAndUseTREXVersion(opts *bind.TransactOpts, _version ITREXImplementationAuthorityVersion, _trex ITREXImplementationAuthorityTREXContracts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.contract.Transact(opts, "addAndUseTREXVersion", _version, _trex)
}

// AddAndUseTREXVersion is a paid mutator transaction binding the contract method 0x71673bd0.
//
// Solidity: function addAndUseTREXVersion((uint8,uint8,uint8) _version, (address,address,address,address,address,address) _trex) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) AddAndUseTREXVersion(_version ITREXImplementationAuthorityVersion, _trex ITREXImplementationAuthorityTREXContracts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.AddAndUseTREXVersion(&_ITREXImplementationAuthority.TransactOpts, _version, _trex)
}

// AddAndUseTREXVersion is a paid mutator transaction binding the contract method 0x71673bd0.
//
// Solidity: function addAndUseTREXVersion((uint8,uint8,uint8) _version, (address,address,address,address,address,address) _trex) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorSession) AddAndUseTREXVersion(_version ITREXImplementationAuthorityVersion, _trex ITREXImplementationAuthorityTREXContracts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.AddAndUseTREXVersion(&_ITREXImplementationAuthority.TransactOpts, _version, _trex)
}

// AddTREXVersion is a paid mutator transaction binding the contract method 0x9585548a.
//
// Solidity: function addTREXVersion((uint8,uint8,uint8) _version, (address,address,address,address,address,address) _trex) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactor) AddTREXVersion(opts *bind.TransactOpts, _version ITREXImplementationAuthorityVersion, _trex ITREXImplementationAuthorityTREXContracts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.contract.Transact(opts, "addTREXVersion", _version, _trex)
}

// AddTREXVersion is a paid mutator transaction binding the contract method 0x9585548a.
//
// Solidity: function addTREXVersion((uint8,uint8,uint8) _version, (address,address,address,address,address,address) _trex) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) AddTREXVersion(_version ITREXImplementationAuthorityVersion, _trex ITREXImplementationAuthorityTREXContracts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.AddTREXVersion(&_ITREXImplementationAuthority.TransactOpts, _version, _trex)
}

// AddTREXVersion is a paid mutator transaction binding the contract method 0x9585548a.
//
// Solidity: function addTREXVersion((uint8,uint8,uint8) _version, (address,address,address,address,address,address) _trex) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorSession) AddTREXVersion(_version ITREXImplementationAuthorityVersion, _trex ITREXImplementationAuthorityTREXContracts) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.AddTREXVersion(&_ITREXImplementationAuthority.TransactOpts, _version, _trex)
}

// ChangeImplementationAuthority is a paid mutator transaction binding the contract method 0x7f82a5e7.
//
// Solidity: function changeImplementationAuthority(address _token, address _newImplementationAuthority) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactor) ChangeImplementationAuthority(opts *bind.TransactOpts, _token common.Address, _newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.contract.Transact(opts, "changeImplementationAuthority", _token, _newImplementationAuthority)
}

// ChangeImplementationAuthority is a paid mutator transaction binding the contract method 0x7f82a5e7.
//
// Solidity: function changeImplementationAuthority(address _token, address _newImplementationAuthority) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) ChangeImplementationAuthority(_token common.Address, _newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.ChangeImplementationAuthority(&_ITREXImplementationAuthority.TransactOpts, _token, _newImplementationAuthority)
}

// ChangeImplementationAuthority is a paid mutator transaction binding the contract method 0x7f82a5e7.
//
// Solidity: function changeImplementationAuthority(address _token, address _newImplementationAuthority) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorSession) ChangeImplementationAuthority(_token common.Address, _newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.ChangeImplementationAuthority(&_ITREXImplementationAuthority.TransactOpts, _token, _newImplementationAuthority)
}

// FetchVersion is a paid mutator transaction binding the contract method 0x0f3ca8ca.
//
// Solidity: function fetchVersion((uint8,uint8,uint8) _version) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactor) FetchVersion(opts *bind.TransactOpts, _version ITREXImplementationAuthorityVersion) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.contract.Transact(opts, "fetchVersion", _version)
}

// FetchVersion is a paid mutator transaction binding the contract method 0x0f3ca8ca.
//
// Solidity: function fetchVersion((uint8,uint8,uint8) _version) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) FetchVersion(_version ITREXImplementationAuthorityVersion) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.FetchVersion(&_ITREXImplementationAuthority.TransactOpts, _version)
}

// FetchVersion is a paid mutator transaction binding the contract method 0x0f3ca8ca.
//
// Solidity: function fetchVersion((uint8,uint8,uint8) _version) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorSession) FetchVersion(_version ITREXImplementationAuthorityVersion) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.FetchVersion(&_ITREXImplementationAuthority.TransactOpts, _version)
}

// SetIAFactory is a paid mutator transaction binding the contract method 0xcf49020e.
//
// Solidity: function setIAFactory(address iaFactory) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactor) SetIAFactory(opts *bind.TransactOpts, iaFactory common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.contract.Transact(opts, "setIAFactory", iaFactory)
}

// SetIAFactory is a paid mutator transaction binding the contract method 0xcf49020e.
//
// Solidity: function setIAFactory(address iaFactory) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) SetIAFactory(iaFactory common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.SetIAFactory(&_ITREXImplementationAuthority.TransactOpts, iaFactory)
}

// SetIAFactory is a paid mutator transaction binding the contract method 0xcf49020e.
//
// Solidity: function setIAFactory(address iaFactory) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorSession) SetIAFactory(iaFactory common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.SetIAFactory(&_ITREXImplementationAuthority.TransactOpts, iaFactory)
}

// SetTREXFactory is a paid mutator transaction binding the contract method 0x6df23789.
//
// Solidity: function setTREXFactory(address trexFactory) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactor) SetTREXFactory(opts *bind.TransactOpts, trexFactory common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.contract.Transact(opts, "setTREXFactory", trexFactory)
}

// SetTREXFactory is a paid mutator transaction binding the contract method 0x6df23789.
//
// Solidity: function setTREXFactory(address trexFactory) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) SetTREXFactory(trexFactory common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.SetTREXFactory(&_ITREXImplementationAuthority.TransactOpts, trexFactory)
}

// SetTREXFactory is a paid mutator transaction binding the contract method 0x6df23789.
//
// Solidity: function setTREXFactory(address trexFactory) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorSession) SetTREXFactory(trexFactory common.Address) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.SetTREXFactory(&_ITREXImplementationAuthority.TransactOpts, trexFactory)
}

// UseTREXVersion is a paid mutator transaction binding the contract method 0xf38d2491.
//
// Solidity: function useTREXVersion((uint8,uint8,uint8) _version) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactor) UseTREXVersion(opts *bind.TransactOpts, _version ITREXImplementationAuthorityVersion) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.contract.Transact(opts, "useTREXVersion", _version)
}

// UseTREXVersion is a paid mutator transaction binding the contract method 0xf38d2491.
//
// Solidity: function useTREXVersion((uint8,uint8,uint8) _version) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthoritySession) UseTREXVersion(_version ITREXImplementationAuthorityVersion) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.UseTREXVersion(&_ITREXImplementationAuthority.TransactOpts, _version)
}

// UseTREXVersion is a paid mutator transaction binding the contract method 0xf38d2491.
//
// Solidity: function useTREXVersion((uint8,uint8,uint8) _version) returns()
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityTransactorSession) UseTREXVersion(_version ITREXImplementationAuthorityVersion) (*types.Transaction, error) {
	return _ITREXImplementationAuthority.Contract.UseTREXVersion(&_ITREXImplementationAuthority.TransactOpts, _version)
}

// ITREXImplementationAuthorityIAFactorySetIterator is returned from FilterIAFactorySet and is used to iterate over the raw logs and unpacked data for IAFactorySet events raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityIAFactorySetIterator struct {
	Event *ITREXImplementationAuthorityIAFactorySet // Event containing the contract specifics and raw log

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
func (it *ITREXImplementationAuthorityIAFactorySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXImplementationAuthorityIAFactorySet)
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
		it.Event = new(ITREXImplementationAuthorityIAFactorySet)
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
func (it *ITREXImplementationAuthorityIAFactorySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXImplementationAuthorityIAFactorySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXImplementationAuthorityIAFactorySet represents a IAFactorySet event raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityIAFactorySet struct {
	IaFactory common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterIAFactorySet is a free log retrieval operation binding the contract event 0x5fb25b36f93b3d8443f7502abdc1157f581f15db724459ffb2800fce6132a008.
//
// Solidity: event IAFactorySet(address indexed iaFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) FilterIAFactorySet(opts *bind.FilterOpts, iaFactory []common.Address) (*ITREXImplementationAuthorityIAFactorySetIterator, error) {

	var iaFactoryRule []interface{}
	for _, iaFactoryItem := range iaFactory {
		iaFactoryRule = append(iaFactoryRule, iaFactoryItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.FilterLogs(opts, "IAFactorySet", iaFactoryRule)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityIAFactorySetIterator{contract: _ITREXImplementationAuthority.contract, event: "IAFactorySet", logs: logs, sub: sub}, nil
}

// WatchIAFactorySet is a free log subscription operation binding the contract event 0x5fb25b36f93b3d8443f7502abdc1157f581f15db724459ffb2800fce6132a008.
//
// Solidity: event IAFactorySet(address indexed iaFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) WatchIAFactorySet(opts *bind.WatchOpts, sink chan<- *ITREXImplementationAuthorityIAFactorySet, iaFactory []common.Address) (event.Subscription, error) {

	var iaFactoryRule []interface{}
	for _, iaFactoryItem := range iaFactory {
		iaFactoryRule = append(iaFactoryRule, iaFactoryItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.WatchLogs(opts, "IAFactorySet", iaFactoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXImplementationAuthorityIAFactorySet)
				if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "IAFactorySet", log); err != nil {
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

// ParseIAFactorySet is a log parse operation binding the contract event 0x5fb25b36f93b3d8443f7502abdc1157f581f15db724459ffb2800fce6132a008.
//
// Solidity: event IAFactorySet(address indexed iaFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) ParseIAFactorySet(log types.Log) (*ITREXImplementationAuthorityIAFactorySet, error) {
	event := new(ITREXImplementationAuthorityIAFactorySet)
	if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "IAFactorySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXImplementationAuthorityImplementationAuthorityChangedIterator is returned from FilterImplementationAuthorityChanged and is used to iterate over the raw logs and unpacked data for ImplementationAuthorityChanged events raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityImplementationAuthorityChangedIterator struct {
	Event *ITREXImplementationAuthorityImplementationAuthorityChanged // Event containing the contract specifics and raw log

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
func (it *ITREXImplementationAuthorityImplementationAuthorityChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXImplementationAuthorityImplementationAuthorityChanged)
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
		it.Event = new(ITREXImplementationAuthorityImplementationAuthorityChanged)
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
func (it *ITREXImplementationAuthorityImplementationAuthorityChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXImplementationAuthorityImplementationAuthorityChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXImplementationAuthorityImplementationAuthorityChanged represents a ImplementationAuthorityChanged event raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityImplementationAuthorityChanged struct {
	Token                      common.Address
	NewImplementationAuthority common.Address
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterImplementationAuthorityChanged is a free log retrieval operation binding the contract event 0xf79ab4f8584958d3168dac16d1d96119f728316536f50639339b4202837051c8.
//
// Solidity: event ImplementationAuthorityChanged(address indexed _token, address indexed _newImplementationAuthority)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) FilterImplementationAuthorityChanged(opts *bind.FilterOpts, _token []common.Address, _newImplementationAuthority []common.Address) (*ITREXImplementationAuthorityImplementationAuthorityChangedIterator, error) {

	var _tokenRule []interface{}
	for _, _tokenItem := range _token {
		_tokenRule = append(_tokenRule, _tokenItem)
	}
	var _newImplementationAuthorityRule []interface{}
	for _, _newImplementationAuthorityItem := range _newImplementationAuthority {
		_newImplementationAuthorityRule = append(_newImplementationAuthorityRule, _newImplementationAuthorityItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.FilterLogs(opts, "ImplementationAuthorityChanged", _tokenRule, _newImplementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityImplementationAuthorityChangedIterator{contract: _ITREXImplementationAuthority.contract, event: "ImplementationAuthorityChanged", logs: logs, sub: sub}, nil
}

// WatchImplementationAuthorityChanged is a free log subscription operation binding the contract event 0xf79ab4f8584958d3168dac16d1d96119f728316536f50639339b4202837051c8.
//
// Solidity: event ImplementationAuthorityChanged(address indexed _token, address indexed _newImplementationAuthority)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) WatchImplementationAuthorityChanged(opts *bind.WatchOpts, sink chan<- *ITREXImplementationAuthorityImplementationAuthorityChanged, _token []common.Address, _newImplementationAuthority []common.Address) (event.Subscription, error) {

	var _tokenRule []interface{}
	for _, _tokenItem := range _token {
		_tokenRule = append(_tokenRule, _tokenItem)
	}
	var _newImplementationAuthorityRule []interface{}
	for _, _newImplementationAuthorityItem := range _newImplementationAuthority {
		_newImplementationAuthorityRule = append(_newImplementationAuthorityRule, _newImplementationAuthorityItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.WatchLogs(opts, "ImplementationAuthorityChanged", _tokenRule, _newImplementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXImplementationAuthorityImplementationAuthorityChanged)
				if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "ImplementationAuthorityChanged", log); err != nil {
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

// ParseImplementationAuthorityChanged is a log parse operation binding the contract event 0xf79ab4f8584958d3168dac16d1d96119f728316536f50639339b4202837051c8.
//
// Solidity: event ImplementationAuthorityChanged(address indexed _token, address indexed _newImplementationAuthority)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) ParseImplementationAuthorityChanged(log types.Log) (*ITREXImplementationAuthorityImplementationAuthorityChanged, error) {
	event := new(ITREXImplementationAuthorityImplementationAuthorityChanged)
	if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "ImplementationAuthorityChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXImplementationAuthorityImplementationAuthoritySetIterator is returned from FilterImplementationAuthoritySet and is used to iterate over the raw logs and unpacked data for ImplementationAuthoritySet events raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityImplementationAuthoritySetIterator struct {
	Event *ITREXImplementationAuthorityImplementationAuthoritySet // Event containing the contract specifics and raw log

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
func (it *ITREXImplementationAuthorityImplementationAuthoritySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXImplementationAuthorityImplementationAuthoritySet)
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
		it.Event = new(ITREXImplementationAuthorityImplementationAuthoritySet)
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
func (it *ITREXImplementationAuthorityImplementationAuthoritySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXImplementationAuthorityImplementationAuthoritySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXImplementationAuthorityImplementationAuthoritySet represents a ImplementationAuthoritySet event raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityImplementationAuthoritySet struct {
	ReferenceStatus bool
	TrexFactory     common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterImplementationAuthoritySet is a free log retrieval operation binding the contract event 0x2a6aba4ff896a38777fb29a590abf5d340a4ba64314bcadf68be9c3ee92b485a.
//
// Solidity: event ImplementationAuthoritySet(bool referenceStatus, address trexFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) FilterImplementationAuthoritySet(opts *bind.FilterOpts) (*ITREXImplementationAuthorityImplementationAuthoritySetIterator, error) {

	logs, sub, err := _ITREXImplementationAuthority.contract.FilterLogs(opts, "ImplementationAuthoritySet")
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityImplementationAuthoritySetIterator{contract: _ITREXImplementationAuthority.contract, event: "ImplementationAuthoritySet", logs: logs, sub: sub}, nil
}

// WatchImplementationAuthoritySet is a free log subscription operation binding the contract event 0x2a6aba4ff896a38777fb29a590abf5d340a4ba64314bcadf68be9c3ee92b485a.
//
// Solidity: event ImplementationAuthoritySet(bool referenceStatus, address trexFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) WatchImplementationAuthoritySet(opts *bind.WatchOpts, sink chan<- *ITREXImplementationAuthorityImplementationAuthoritySet) (event.Subscription, error) {

	logs, sub, err := _ITREXImplementationAuthority.contract.WatchLogs(opts, "ImplementationAuthoritySet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXImplementationAuthorityImplementationAuthoritySet)
				if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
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

// ParseImplementationAuthoritySet is a log parse operation binding the contract event 0x2a6aba4ff896a38777fb29a590abf5d340a4ba64314bcadf68be9c3ee92b485a.
//
// Solidity: event ImplementationAuthoritySet(bool referenceStatus, address trexFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) ParseImplementationAuthoritySet(log types.Log) (*ITREXImplementationAuthorityImplementationAuthoritySet, error) {
	event := new(ITREXImplementationAuthorityImplementationAuthoritySet)
	if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXImplementationAuthorityTREXFactorySetIterator is returned from FilterTREXFactorySet and is used to iterate over the raw logs and unpacked data for TREXFactorySet events raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityTREXFactorySetIterator struct {
	Event *ITREXImplementationAuthorityTREXFactorySet // Event containing the contract specifics and raw log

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
func (it *ITREXImplementationAuthorityTREXFactorySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXImplementationAuthorityTREXFactorySet)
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
		it.Event = new(ITREXImplementationAuthorityTREXFactorySet)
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
func (it *ITREXImplementationAuthorityTREXFactorySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXImplementationAuthorityTREXFactorySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXImplementationAuthorityTREXFactorySet represents a TREXFactorySet event raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityTREXFactorySet struct {
	TrexFactory common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTREXFactorySet is a free log retrieval operation binding the contract event 0xf068c7797c3b666af662a0e2f018804080dc37610a1b82b55006872b06d30ef5.
//
// Solidity: event TREXFactorySet(address indexed trexFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) FilterTREXFactorySet(opts *bind.FilterOpts, trexFactory []common.Address) (*ITREXImplementationAuthorityTREXFactorySetIterator, error) {

	var trexFactoryRule []interface{}
	for _, trexFactoryItem := range trexFactory {
		trexFactoryRule = append(trexFactoryRule, trexFactoryItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.FilterLogs(opts, "TREXFactorySet", trexFactoryRule)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityTREXFactorySetIterator{contract: _ITREXImplementationAuthority.contract, event: "TREXFactorySet", logs: logs, sub: sub}, nil
}

// WatchTREXFactorySet is a free log subscription operation binding the contract event 0xf068c7797c3b666af662a0e2f018804080dc37610a1b82b55006872b06d30ef5.
//
// Solidity: event TREXFactorySet(address indexed trexFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) WatchTREXFactorySet(opts *bind.WatchOpts, sink chan<- *ITREXImplementationAuthorityTREXFactorySet, trexFactory []common.Address) (event.Subscription, error) {

	var trexFactoryRule []interface{}
	for _, trexFactoryItem := range trexFactory {
		trexFactoryRule = append(trexFactoryRule, trexFactoryItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.WatchLogs(opts, "TREXFactorySet", trexFactoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXImplementationAuthorityTREXFactorySet)
				if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "TREXFactorySet", log); err != nil {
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

// ParseTREXFactorySet is a log parse operation binding the contract event 0xf068c7797c3b666af662a0e2f018804080dc37610a1b82b55006872b06d30ef5.
//
// Solidity: event TREXFactorySet(address indexed trexFactory)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) ParseTREXFactorySet(log types.Log) (*ITREXImplementationAuthorityTREXFactorySet, error) {
	event := new(ITREXImplementationAuthorityTREXFactorySet)
	if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "TREXFactorySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXImplementationAuthorityTREXVersionAddedIterator is returned from FilterTREXVersionAdded and is used to iterate over the raw logs and unpacked data for TREXVersionAdded events raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityTREXVersionAddedIterator struct {
	Event *ITREXImplementationAuthorityTREXVersionAdded // Event containing the contract specifics and raw log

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
func (it *ITREXImplementationAuthorityTREXVersionAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXImplementationAuthorityTREXVersionAdded)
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
		it.Event = new(ITREXImplementationAuthorityTREXVersionAdded)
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
func (it *ITREXImplementationAuthorityTREXVersionAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXImplementationAuthorityTREXVersionAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXImplementationAuthorityTREXVersionAdded represents a TREXVersionAdded event raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityTREXVersionAdded struct {
	Version ITREXImplementationAuthorityVersion
	Trex    ITREXImplementationAuthorityTREXContracts
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTREXVersionAdded is a free log retrieval operation binding the contract event 0xaecad55510e8cbc2b82b73c5c6d78c169403cb719460198f517d41cf7700b71b.
//
// Solidity: event TREXVersionAdded((uint8,uint8,uint8) indexed version, (address,address,address,address,address,address) indexed trex)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) FilterTREXVersionAdded(opts *bind.FilterOpts, version []ITREXImplementationAuthorityVersion, trex []ITREXImplementationAuthorityTREXContracts) (*ITREXImplementationAuthorityTREXVersionAddedIterator, error) {

	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}
	var trexRule []interface{}
	for _, trexItem := range trex {
		trexRule = append(trexRule, trexItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.FilterLogs(opts, "TREXVersionAdded", versionRule, trexRule)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityTREXVersionAddedIterator{contract: _ITREXImplementationAuthority.contract, event: "TREXVersionAdded", logs: logs, sub: sub}, nil
}

// WatchTREXVersionAdded is a free log subscription operation binding the contract event 0xaecad55510e8cbc2b82b73c5c6d78c169403cb719460198f517d41cf7700b71b.
//
// Solidity: event TREXVersionAdded((uint8,uint8,uint8) indexed version, (address,address,address,address,address,address) indexed trex)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) WatchTREXVersionAdded(opts *bind.WatchOpts, sink chan<- *ITREXImplementationAuthorityTREXVersionAdded, version []ITREXImplementationAuthorityVersion, trex []ITREXImplementationAuthorityTREXContracts) (event.Subscription, error) {

	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}
	var trexRule []interface{}
	for _, trexItem := range trex {
		trexRule = append(trexRule, trexItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.WatchLogs(opts, "TREXVersionAdded", versionRule, trexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXImplementationAuthorityTREXVersionAdded)
				if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "TREXVersionAdded", log); err != nil {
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

// ParseTREXVersionAdded is a log parse operation binding the contract event 0xaecad55510e8cbc2b82b73c5c6d78c169403cb719460198f517d41cf7700b71b.
//
// Solidity: event TREXVersionAdded((uint8,uint8,uint8) indexed version, (address,address,address,address,address,address) indexed trex)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) ParseTREXVersionAdded(log types.Log) (*ITREXImplementationAuthorityTREXVersionAdded, error) {
	event := new(ITREXImplementationAuthorityTREXVersionAdded)
	if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "TREXVersionAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXImplementationAuthorityTREXVersionFetchedIterator is returned from FilterTREXVersionFetched and is used to iterate over the raw logs and unpacked data for TREXVersionFetched events raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityTREXVersionFetchedIterator struct {
	Event *ITREXImplementationAuthorityTREXVersionFetched // Event containing the contract specifics and raw log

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
func (it *ITREXImplementationAuthorityTREXVersionFetchedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXImplementationAuthorityTREXVersionFetched)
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
		it.Event = new(ITREXImplementationAuthorityTREXVersionFetched)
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
func (it *ITREXImplementationAuthorityTREXVersionFetchedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXImplementationAuthorityTREXVersionFetchedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXImplementationAuthorityTREXVersionFetched represents a TREXVersionFetched event raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityTREXVersionFetched struct {
	Version ITREXImplementationAuthorityVersion
	Trex    ITREXImplementationAuthorityTREXContracts
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTREXVersionFetched is a free log retrieval operation binding the contract event 0x5846080f2085e3dfad8cb250efdba145f8982d2e81ba7f74478da7fab659322b.
//
// Solidity: event TREXVersionFetched((uint8,uint8,uint8) indexed version, (address,address,address,address,address,address) indexed trex)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) FilterTREXVersionFetched(opts *bind.FilterOpts, version []ITREXImplementationAuthorityVersion, trex []ITREXImplementationAuthorityTREXContracts) (*ITREXImplementationAuthorityTREXVersionFetchedIterator, error) {

	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}
	var trexRule []interface{}
	for _, trexItem := range trex {
		trexRule = append(trexRule, trexItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.FilterLogs(opts, "TREXVersionFetched", versionRule, trexRule)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityTREXVersionFetchedIterator{contract: _ITREXImplementationAuthority.contract, event: "TREXVersionFetched", logs: logs, sub: sub}, nil
}

// WatchTREXVersionFetched is a free log subscription operation binding the contract event 0x5846080f2085e3dfad8cb250efdba145f8982d2e81ba7f74478da7fab659322b.
//
// Solidity: event TREXVersionFetched((uint8,uint8,uint8) indexed version, (address,address,address,address,address,address) indexed trex)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) WatchTREXVersionFetched(opts *bind.WatchOpts, sink chan<- *ITREXImplementationAuthorityTREXVersionFetched, version []ITREXImplementationAuthorityVersion, trex []ITREXImplementationAuthorityTREXContracts) (event.Subscription, error) {

	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}
	var trexRule []interface{}
	for _, trexItem := range trex {
		trexRule = append(trexRule, trexItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.WatchLogs(opts, "TREXVersionFetched", versionRule, trexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXImplementationAuthorityTREXVersionFetched)
				if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "TREXVersionFetched", log); err != nil {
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

// ParseTREXVersionFetched is a log parse operation binding the contract event 0x5846080f2085e3dfad8cb250efdba145f8982d2e81ba7f74478da7fab659322b.
//
// Solidity: event TREXVersionFetched((uint8,uint8,uint8) indexed version, (address,address,address,address,address,address) indexed trex)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) ParseTREXVersionFetched(log types.Log) (*ITREXImplementationAuthorityTREXVersionFetched, error) {
	event := new(ITREXImplementationAuthorityTREXVersionFetched)
	if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "TREXVersionFetched", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXImplementationAuthorityVersionUpdatedIterator is returned from FilterVersionUpdated and is used to iterate over the raw logs and unpacked data for VersionUpdated events raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityVersionUpdatedIterator struct {
	Event *ITREXImplementationAuthorityVersionUpdated // Event containing the contract specifics and raw log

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
func (it *ITREXImplementationAuthorityVersionUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXImplementationAuthorityVersionUpdated)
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
		it.Event = new(ITREXImplementationAuthorityVersionUpdated)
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
func (it *ITREXImplementationAuthorityVersionUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXImplementationAuthorityVersionUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXImplementationAuthorityVersionUpdated represents a VersionUpdated event raised by the ITREXImplementationAuthority contract.
type ITREXImplementationAuthorityVersionUpdated struct {
	Version ITREXImplementationAuthorityVersion
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterVersionUpdated is a free log retrieval operation binding the contract event 0x0a46bc1766225d5a82bc50155575dc428902e93470e34ceaf7e0faae128fe0ab.
//
// Solidity: event VersionUpdated((uint8,uint8,uint8) indexed version)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) FilterVersionUpdated(opts *bind.FilterOpts, version []ITREXImplementationAuthorityVersion) (*ITREXImplementationAuthorityVersionUpdatedIterator, error) {

	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.FilterLogs(opts, "VersionUpdated", versionRule)
	if err != nil {
		return nil, err
	}
	return &ITREXImplementationAuthorityVersionUpdatedIterator{contract: _ITREXImplementationAuthority.contract, event: "VersionUpdated", logs: logs, sub: sub}, nil
}

// WatchVersionUpdated is a free log subscription operation binding the contract event 0x0a46bc1766225d5a82bc50155575dc428902e93470e34ceaf7e0faae128fe0ab.
//
// Solidity: event VersionUpdated((uint8,uint8,uint8) indexed version)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) WatchVersionUpdated(opts *bind.WatchOpts, sink chan<- *ITREXImplementationAuthorityVersionUpdated, version []ITREXImplementationAuthorityVersion) (event.Subscription, error) {

	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ITREXImplementationAuthority.contract.WatchLogs(opts, "VersionUpdated", versionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXImplementationAuthorityVersionUpdated)
				if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "VersionUpdated", log); err != nil {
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

// ParseVersionUpdated is a log parse operation binding the contract event 0x0a46bc1766225d5a82bc50155575dc428902e93470e34ceaf7e0faae128fe0ab.
//
// Solidity: event VersionUpdated((uint8,uint8,uint8) indexed version)
func (_ITREXImplementationAuthority *ITREXImplementationAuthorityFilterer) ParseVersionUpdated(log types.Log) (*ITREXImplementationAuthorityVersionUpdated, error) {
	event := new(ITREXImplementationAuthorityVersionUpdated)
	if err := _ITREXImplementationAuthority.contract.UnpackLog(event, "VersionUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
