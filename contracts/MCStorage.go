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

// MCStorageMetaData contains all meta data concerning the MCStorage contract.
var MCStorageMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x6080604052348015600f57600080fd5b50603f80601d6000396000f3fe6080604052600080fdfea26469706673582212201db3fdfc974367cd21c92de11ba8ae14b9cd8ee4c87d746831957aacd407ae1264736f6c63430008110033",
}

// MCStorageABI is the input ABI used to generate the binding from.
// Deprecated: Use MCStorageMetaData.ABI instead.
var MCStorageABI = MCStorageMetaData.ABI

// MCStorageBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use MCStorageMetaData.Bin instead.
var MCStorageBin = MCStorageMetaData.Bin

// DeployMCStorage deploys a new Ethereum contract, binding an instance of MCStorage to it.
func DeployMCStorage(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *MCStorage, error) {
	parsed, err := MCStorageMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(MCStorageBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &MCStorage{MCStorageCaller: MCStorageCaller{contract: contract}, MCStorageTransactor: MCStorageTransactor{contract: contract}, MCStorageFilterer: MCStorageFilterer{contract: contract}}, nil
}

// MCStorage is an auto generated Go binding around an Ethereum contract.
type MCStorage struct {
	MCStorageCaller     // Read-only binding to the contract
	MCStorageTransactor // Write-only binding to the contract
	MCStorageFilterer   // Log filterer for contract events
}

// MCStorageCaller is an auto generated read-only Go binding around an Ethereum contract.
type MCStorageCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MCStorageTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MCStorageTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MCStorageFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MCStorageFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MCStorageSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MCStorageSession struct {
	Contract     *MCStorage        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MCStorageCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MCStorageCallerSession struct {
	Contract *MCStorageCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// MCStorageTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MCStorageTransactorSession struct {
	Contract     *MCStorageTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// MCStorageRaw is an auto generated low-level Go binding around an Ethereum contract.
type MCStorageRaw struct {
	Contract *MCStorage // Generic contract binding to access the raw methods on
}

// MCStorageCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MCStorageCallerRaw struct {
	Contract *MCStorageCaller // Generic read-only contract binding to access the raw methods on
}

// MCStorageTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MCStorageTransactorRaw struct {
	Contract *MCStorageTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMCStorage creates a new instance of MCStorage, bound to a specific deployed contract.
func NewMCStorage(address common.Address, backend bind.ContractBackend) (*MCStorage, error) {
	contract, err := bindMCStorage(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MCStorage{MCStorageCaller: MCStorageCaller{contract: contract}, MCStorageTransactor: MCStorageTransactor{contract: contract}, MCStorageFilterer: MCStorageFilterer{contract: contract}}, nil
}

// NewMCStorageCaller creates a new read-only instance of MCStorage, bound to a specific deployed contract.
func NewMCStorageCaller(address common.Address, caller bind.ContractCaller) (*MCStorageCaller, error) {
	contract, err := bindMCStorage(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MCStorageCaller{contract: contract}, nil
}

// NewMCStorageTransactor creates a new write-only instance of MCStorage, bound to a specific deployed contract.
func NewMCStorageTransactor(address common.Address, transactor bind.ContractTransactor) (*MCStorageTransactor, error) {
	contract, err := bindMCStorage(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MCStorageTransactor{contract: contract}, nil
}

// NewMCStorageFilterer creates a new log filterer instance of MCStorage, bound to a specific deployed contract.
func NewMCStorageFilterer(address common.Address, filterer bind.ContractFilterer) (*MCStorageFilterer, error) {
	contract, err := bindMCStorage(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MCStorageFilterer{contract: contract}, nil
}

// bindMCStorage binds a generic wrapper to an already deployed contract.
func bindMCStorage(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MCStorageMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MCStorage *MCStorageRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MCStorage.Contract.MCStorageCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MCStorage *MCStorageRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MCStorage.Contract.MCStorageTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MCStorage *MCStorageRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MCStorage.Contract.MCStorageTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MCStorage *MCStorageCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MCStorage.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MCStorage *MCStorageTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MCStorage.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MCStorage *MCStorageTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MCStorage.Contract.contract.Transact(opts, method, params...)
}
