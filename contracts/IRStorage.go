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

// IRStorageMetaData contains all meta data concerning the IRStorage contract.
var IRStorageMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x6080604052348015600f57600080fd5b50603f80601d6000396000f3fe6080604052600080fdfea2646970667358221220fbe3b2bbb41f363cc7119264acf86722983053f13dbe8d95d514b47aa9a4f05864736f6c63430008110033",
}

// IRStorageABI is the input ABI used to generate the binding from.
// Deprecated: Use IRStorageMetaData.ABI instead.
var IRStorageABI = IRStorageMetaData.ABI

// IRStorageBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use IRStorageMetaData.Bin instead.
var IRStorageBin = IRStorageMetaData.Bin

// DeployIRStorage deploys a new Ethereum contract, binding an instance of IRStorage to it.
func DeployIRStorage(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *IRStorage, error) {
	parsed, err := IRStorageMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(IRStorageBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &IRStorage{IRStorageCaller: IRStorageCaller{contract: contract}, IRStorageTransactor: IRStorageTransactor{contract: contract}, IRStorageFilterer: IRStorageFilterer{contract: contract}}, nil
}

// IRStorage is an auto generated Go binding around an Ethereum contract.
type IRStorage struct {
	IRStorageCaller     // Read-only binding to the contract
	IRStorageTransactor // Write-only binding to the contract
	IRStorageFilterer   // Log filterer for contract events
}

// IRStorageCaller is an auto generated read-only Go binding around an Ethereum contract.
type IRStorageCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRStorageTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IRStorageTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRStorageFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IRStorageFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRStorageSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IRStorageSession struct {
	Contract     *IRStorage        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IRStorageCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IRStorageCallerSession struct {
	Contract *IRStorageCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// IRStorageTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IRStorageTransactorSession struct {
	Contract     *IRStorageTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// IRStorageRaw is an auto generated low-level Go binding around an Ethereum contract.
type IRStorageRaw struct {
	Contract *IRStorage // Generic contract binding to access the raw methods on
}

// IRStorageCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IRStorageCallerRaw struct {
	Contract *IRStorageCaller // Generic read-only contract binding to access the raw methods on
}

// IRStorageTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IRStorageTransactorRaw struct {
	Contract *IRStorageTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIRStorage creates a new instance of IRStorage, bound to a specific deployed contract.
func NewIRStorage(address common.Address, backend bind.ContractBackend) (*IRStorage, error) {
	contract, err := bindIRStorage(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IRStorage{IRStorageCaller: IRStorageCaller{contract: contract}, IRStorageTransactor: IRStorageTransactor{contract: contract}, IRStorageFilterer: IRStorageFilterer{contract: contract}}, nil
}

// NewIRStorageCaller creates a new read-only instance of IRStorage, bound to a specific deployed contract.
func NewIRStorageCaller(address common.Address, caller bind.ContractCaller) (*IRStorageCaller, error) {
	contract, err := bindIRStorage(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IRStorageCaller{contract: contract}, nil
}

// NewIRStorageTransactor creates a new write-only instance of IRStorage, bound to a specific deployed contract.
func NewIRStorageTransactor(address common.Address, transactor bind.ContractTransactor) (*IRStorageTransactor, error) {
	contract, err := bindIRStorage(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IRStorageTransactor{contract: contract}, nil
}

// NewIRStorageFilterer creates a new log filterer instance of IRStorage, bound to a specific deployed contract.
func NewIRStorageFilterer(address common.Address, filterer bind.ContractFilterer) (*IRStorageFilterer, error) {
	contract, err := bindIRStorage(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IRStorageFilterer{contract: contract}, nil
}

// bindIRStorage binds a generic wrapper to an already deployed contract.
func bindIRStorage(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IRStorageMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRStorage *IRStorageRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRStorage.Contract.IRStorageCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRStorage *IRStorageRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRStorage.Contract.IRStorageTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRStorage *IRStorageRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRStorage.Contract.IRStorageTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRStorage *IRStorageCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRStorage.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRStorage *IRStorageTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRStorage.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRStorage *IRStorageTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRStorage.Contract.contract.Transact(opts, method, params...)
}
