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

// TIRStorageMetaData contains all meta data concerning the TIRStorage contract.
var TIRStorageMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x6080604052348015600f57600080fd5b50603f80601d6000396000f3fe6080604052600080fdfea26469706673582212209bdcf0125e235a45d79087211176b599e9a208c355d73b9bebaf993fcde70bde64736f6c63430008110033",
}

// TIRStorageABI is the input ABI used to generate the binding from.
// Deprecated: Use TIRStorageMetaData.ABI instead.
var TIRStorageABI = TIRStorageMetaData.ABI

// TIRStorageBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TIRStorageMetaData.Bin instead.
var TIRStorageBin = TIRStorageMetaData.Bin

// DeployTIRStorage deploys a new Ethereum contract, binding an instance of TIRStorage to it.
func DeployTIRStorage(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *TIRStorage, error) {
	parsed, err := TIRStorageMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TIRStorageBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &TIRStorage{TIRStorageCaller: TIRStorageCaller{contract: contract}, TIRStorageTransactor: TIRStorageTransactor{contract: contract}, TIRStorageFilterer: TIRStorageFilterer{contract: contract}}, nil
}

// TIRStorage is an auto generated Go binding around an Ethereum contract.
type TIRStorage struct {
	TIRStorageCaller     // Read-only binding to the contract
	TIRStorageTransactor // Write-only binding to the contract
	TIRStorageFilterer   // Log filterer for contract events
}

// TIRStorageCaller is an auto generated read-only Go binding around an Ethereum contract.
type TIRStorageCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TIRStorageTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TIRStorageTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TIRStorageFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TIRStorageFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TIRStorageSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TIRStorageSession struct {
	Contract     *TIRStorage       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TIRStorageCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TIRStorageCallerSession struct {
	Contract *TIRStorageCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// TIRStorageTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TIRStorageTransactorSession struct {
	Contract     *TIRStorageTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// TIRStorageRaw is an auto generated low-level Go binding around an Ethereum contract.
type TIRStorageRaw struct {
	Contract *TIRStorage // Generic contract binding to access the raw methods on
}

// TIRStorageCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TIRStorageCallerRaw struct {
	Contract *TIRStorageCaller // Generic read-only contract binding to access the raw methods on
}

// TIRStorageTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TIRStorageTransactorRaw struct {
	Contract *TIRStorageTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTIRStorage creates a new instance of TIRStorage, bound to a specific deployed contract.
func NewTIRStorage(address common.Address, backend bind.ContractBackend) (*TIRStorage, error) {
	contract, err := bindTIRStorage(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TIRStorage{TIRStorageCaller: TIRStorageCaller{contract: contract}, TIRStorageTransactor: TIRStorageTransactor{contract: contract}, TIRStorageFilterer: TIRStorageFilterer{contract: contract}}, nil
}

// NewTIRStorageCaller creates a new read-only instance of TIRStorage, bound to a specific deployed contract.
func NewTIRStorageCaller(address common.Address, caller bind.ContractCaller) (*TIRStorageCaller, error) {
	contract, err := bindTIRStorage(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TIRStorageCaller{contract: contract}, nil
}

// NewTIRStorageTransactor creates a new write-only instance of TIRStorage, bound to a specific deployed contract.
func NewTIRStorageTransactor(address common.Address, transactor bind.ContractTransactor) (*TIRStorageTransactor, error) {
	contract, err := bindTIRStorage(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TIRStorageTransactor{contract: contract}, nil
}

// NewTIRStorageFilterer creates a new log filterer instance of TIRStorage, bound to a specific deployed contract.
func NewTIRStorageFilterer(address common.Address, filterer bind.ContractFilterer) (*TIRStorageFilterer, error) {
	contract, err := bindTIRStorage(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TIRStorageFilterer{contract: contract}, nil
}

// bindTIRStorage binds a generic wrapper to an already deployed contract.
func bindTIRStorage(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TIRStorageMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TIRStorage *TIRStorageRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TIRStorage.Contract.TIRStorageCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TIRStorage *TIRStorageRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TIRStorage.Contract.TIRStorageTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TIRStorage *TIRStorageRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TIRStorage.Contract.TIRStorageTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TIRStorage *TIRStorageCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TIRStorage.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TIRStorage *TIRStorageTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TIRStorage.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TIRStorage *TIRStorageTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TIRStorage.Contract.contract.Transact(opts, method, params...)
}
