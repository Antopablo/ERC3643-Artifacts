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

// VersionMetaData contains all meta data concerning the Version contract.
var VersionMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b5060f58061001f6000396000f3fe6080604052348015600f57600080fd5b506004361060285760003560e01c806354fd4d5014602d575b600080fd5b604080518082018252600581527f322e322e3100000000000000000000000000000000000000000000000000000060208201529051606a91906073565b60405180910390f35b600060208083528351808285015260005b81811015609e578581018301518582016040015282016084565b506000604082860101526040601f19601f830116850101925050509291505056fea2646970667358221220fd209535735e8aabb3736bf99efd11977012ce41f7eda4daefccd8e9c816cacf64736f6c63430008110033",
}

// VersionABI is the input ABI used to generate the binding from.
// Deprecated: Use VersionMetaData.ABI instead.
var VersionABI = VersionMetaData.ABI

// VersionBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VersionMetaData.Bin instead.
var VersionBin = VersionMetaData.Bin

// DeployVersion deploys a new Ethereum contract, binding an instance of Version to it.
func DeployVersion(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Version, error) {
	parsed, err := VersionMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VersionBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Version{VersionCaller: VersionCaller{contract: contract}, VersionTransactor: VersionTransactor{contract: contract}, VersionFilterer: VersionFilterer{contract: contract}}, nil
}

// Version is an auto generated Go binding around an Ethereum contract.
type Version struct {
	VersionCaller     // Read-only binding to the contract
	VersionTransactor // Write-only binding to the contract
	VersionFilterer   // Log filterer for contract events
}

// VersionCaller is an auto generated read-only Go binding around an Ethereum contract.
type VersionCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VersionTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VersionTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VersionFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VersionFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VersionSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VersionSession struct {
	Contract     *Version          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VersionCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VersionCallerSession struct {
	Contract *VersionCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// VersionTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VersionTransactorSession struct {
	Contract     *VersionTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// VersionRaw is an auto generated low-level Go binding around an Ethereum contract.
type VersionRaw struct {
	Contract *Version // Generic contract binding to access the raw methods on
}

// VersionCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VersionCallerRaw struct {
	Contract *VersionCaller // Generic read-only contract binding to access the raw methods on
}

// VersionTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VersionTransactorRaw struct {
	Contract *VersionTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVersion creates a new instance of Version, bound to a specific deployed contract.
func NewVersion(address common.Address, backend bind.ContractBackend) (*Version, error) {
	contract, err := bindVersion(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Version{VersionCaller: VersionCaller{contract: contract}, VersionTransactor: VersionTransactor{contract: contract}, VersionFilterer: VersionFilterer{contract: contract}}, nil
}

// NewVersionCaller creates a new read-only instance of Version, bound to a specific deployed contract.
func NewVersionCaller(address common.Address, caller bind.ContractCaller) (*VersionCaller, error) {
	contract, err := bindVersion(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VersionCaller{contract: contract}, nil
}

// NewVersionTransactor creates a new write-only instance of Version, bound to a specific deployed contract.
func NewVersionTransactor(address common.Address, transactor bind.ContractTransactor) (*VersionTransactor, error) {
	contract, err := bindVersion(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VersionTransactor{contract: contract}, nil
}

// NewVersionFilterer creates a new log filterer instance of Version, bound to a specific deployed contract.
func NewVersionFilterer(address common.Address, filterer bind.ContractFilterer) (*VersionFilterer, error) {
	contract, err := bindVersion(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VersionFilterer{contract: contract}, nil
}

// bindVersion binds a generic wrapper to an already deployed contract.
func bindVersion(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VersionMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Version *VersionRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Version.Contract.VersionCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Version *VersionRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Version.Contract.VersionTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Version *VersionRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Version.Contract.VersionTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Version *VersionCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Version.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Version *VersionTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Version.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Version *VersionTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Version.Contract.contract.Transact(opts, method, params...)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_Version *VersionCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Version.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_Version *VersionSession) Version() (string, error) {
	return _Version.Contract.Version(&_Version.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_Version *VersionCallerSession) Version() (string, error) {
	return _Version.Contract.Version(&_Version.CallOpts)
}
