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

// IRSStorageMetaData contains all meta data concerning the IRSStorage contract.
var IRSStorageMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x6080604052348015600f57600080fd5b50603f80601d6000396000f3fe6080604052600080fdfea26469706673582212204fba9ba78c74b4c4754d7df56005eff170461211cb99eb774202315f8c8a48f164736f6c63430008110033",
}

// IRSStorageABI is the input ABI used to generate the binding from.
// Deprecated: Use IRSStorageMetaData.ABI instead.
var IRSStorageABI = IRSStorageMetaData.ABI

// IRSStorageBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use IRSStorageMetaData.Bin instead.
var IRSStorageBin = IRSStorageMetaData.Bin

// DeployIRSStorage deploys a new Ethereum contract, binding an instance of IRSStorage to it.
func DeployIRSStorage(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *IRSStorage, error) {
	parsed, err := IRSStorageMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(IRSStorageBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &IRSStorage{IRSStorageCaller: IRSStorageCaller{contract: contract}, IRSStorageTransactor: IRSStorageTransactor{contract: contract}, IRSStorageFilterer: IRSStorageFilterer{contract: contract}}, nil
}

// IRSStorage is an auto generated Go binding around an Ethereum contract.
type IRSStorage struct {
	IRSStorageCaller     // Read-only binding to the contract
	IRSStorageTransactor // Write-only binding to the contract
	IRSStorageFilterer   // Log filterer for contract events
}

// IRSStorageCaller is an auto generated read-only Go binding around an Ethereum contract.
type IRSStorageCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRSStorageTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IRSStorageTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRSStorageFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IRSStorageFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRSStorageSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IRSStorageSession struct {
	Contract     *IRSStorage       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IRSStorageCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IRSStorageCallerSession struct {
	Contract *IRSStorageCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// IRSStorageTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IRSStorageTransactorSession struct {
	Contract     *IRSStorageTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// IRSStorageRaw is an auto generated low-level Go binding around an Ethereum contract.
type IRSStorageRaw struct {
	Contract *IRSStorage // Generic contract binding to access the raw methods on
}

// IRSStorageCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IRSStorageCallerRaw struct {
	Contract *IRSStorageCaller // Generic read-only contract binding to access the raw methods on
}

// IRSStorageTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IRSStorageTransactorRaw struct {
	Contract *IRSStorageTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIRSStorage creates a new instance of IRSStorage, bound to a specific deployed contract.
func NewIRSStorage(address common.Address, backend bind.ContractBackend) (*IRSStorage, error) {
	contract, err := bindIRSStorage(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IRSStorage{IRSStorageCaller: IRSStorageCaller{contract: contract}, IRSStorageTransactor: IRSStorageTransactor{contract: contract}, IRSStorageFilterer: IRSStorageFilterer{contract: contract}}, nil
}

// NewIRSStorageCaller creates a new read-only instance of IRSStorage, bound to a specific deployed contract.
func NewIRSStorageCaller(address common.Address, caller bind.ContractCaller) (*IRSStorageCaller, error) {
	contract, err := bindIRSStorage(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IRSStorageCaller{contract: contract}, nil
}

// NewIRSStorageTransactor creates a new write-only instance of IRSStorage, bound to a specific deployed contract.
func NewIRSStorageTransactor(address common.Address, transactor bind.ContractTransactor) (*IRSStorageTransactor, error) {
	contract, err := bindIRSStorage(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IRSStorageTransactor{contract: contract}, nil
}

// NewIRSStorageFilterer creates a new log filterer instance of IRSStorage, bound to a specific deployed contract.
func NewIRSStorageFilterer(address common.Address, filterer bind.ContractFilterer) (*IRSStorageFilterer, error) {
	contract, err := bindIRSStorage(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IRSStorageFilterer{contract: contract}, nil
}

// bindIRSStorage binds a generic wrapper to an already deployed contract.
func bindIRSStorage(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IRSStorageMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRSStorage *IRSStorageRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRSStorage.Contract.IRSStorageCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRSStorage *IRSStorageRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRSStorage.Contract.IRSStorageTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRSStorage *IRSStorageRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRSStorage.Contract.IRSStorageTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRSStorage *IRSStorageCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRSStorage.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRSStorage *IRSStorageTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRSStorage.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRSStorage *IRSStorageTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRSStorage.Contract.contract.Transact(opts, method, params...)
}
