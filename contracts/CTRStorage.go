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

// CTRStorageMetaData contains all meta data concerning the CTRStorage contract.
var CTRStorageMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x6080604052348015600f57600080fd5b50603f80601d6000396000f3fe6080604052600080fdfea26469706673582212200988712e51d9d3858f3a2a2960ed3c392f0c7a271132b0d4d7d6555feec0473864736f6c63430008110033",
}

// CTRStorageABI is the input ABI used to generate the binding from.
// Deprecated: Use CTRStorageMetaData.ABI instead.
var CTRStorageABI = CTRStorageMetaData.ABI

// CTRStorageBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use CTRStorageMetaData.Bin instead.
var CTRStorageBin = CTRStorageMetaData.Bin

// DeployCTRStorage deploys a new Ethereum contract, binding an instance of CTRStorage to it.
func DeployCTRStorage(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *CTRStorage, error) {
	parsed, err := CTRStorageMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(CTRStorageBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &CTRStorage{CTRStorageCaller: CTRStorageCaller{contract: contract}, CTRStorageTransactor: CTRStorageTransactor{contract: contract}, CTRStorageFilterer: CTRStorageFilterer{contract: contract}}, nil
}

// CTRStorage is an auto generated Go binding around an Ethereum contract.
type CTRStorage struct {
	CTRStorageCaller     // Read-only binding to the contract
	CTRStorageTransactor // Write-only binding to the contract
	CTRStorageFilterer   // Log filterer for contract events
}

// CTRStorageCaller is an auto generated read-only Go binding around an Ethereum contract.
type CTRStorageCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CTRStorageTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CTRStorageTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CTRStorageFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CTRStorageFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CTRStorageSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CTRStorageSession struct {
	Contract     *CTRStorage       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CTRStorageCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CTRStorageCallerSession struct {
	Contract *CTRStorageCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// CTRStorageTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CTRStorageTransactorSession struct {
	Contract     *CTRStorageTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// CTRStorageRaw is an auto generated low-level Go binding around an Ethereum contract.
type CTRStorageRaw struct {
	Contract *CTRStorage // Generic contract binding to access the raw methods on
}

// CTRStorageCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CTRStorageCallerRaw struct {
	Contract *CTRStorageCaller // Generic read-only contract binding to access the raw methods on
}

// CTRStorageTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CTRStorageTransactorRaw struct {
	Contract *CTRStorageTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCTRStorage creates a new instance of CTRStorage, bound to a specific deployed contract.
func NewCTRStorage(address common.Address, backend bind.ContractBackend) (*CTRStorage, error) {
	contract, err := bindCTRStorage(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CTRStorage{CTRStorageCaller: CTRStorageCaller{contract: contract}, CTRStorageTransactor: CTRStorageTransactor{contract: contract}, CTRStorageFilterer: CTRStorageFilterer{contract: contract}}, nil
}

// NewCTRStorageCaller creates a new read-only instance of CTRStorage, bound to a specific deployed contract.
func NewCTRStorageCaller(address common.Address, caller bind.ContractCaller) (*CTRStorageCaller, error) {
	contract, err := bindCTRStorage(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CTRStorageCaller{contract: contract}, nil
}

// NewCTRStorageTransactor creates a new write-only instance of CTRStorage, bound to a specific deployed contract.
func NewCTRStorageTransactor(address common.Address, transactor bind.ContractTransactor) (*CTRStorageTransactor, error) {
	contract, err := bindCTRStorage(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CTRStorageTransactor{contract: contract}, nil
}

// NewCTRStorageFilterer creates a new log filterer instance of CTRStorage, bound to a specific deployed contract.
func NewCTRStorageFilterer(address common.Address, filterer bind.ContractFilterer) (*CTRStorageFilterer, error) {
	contract, err := bindCTRStorage(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CTRStorageFilterer{contract: contract}, nil
}

// bindCTRStorage binds a generic wrapper to an already deployed contract.
func bindCTRStorage(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CTRStorageMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CTRStorage *CTRStorageRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CTRStorage.Contract.CTRStorageCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CTRStorage *CTRStorageRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CTRStorage.Contract.CTRStorageTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CTRStorage *CTRStorageRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CTRStorage.Contract.CTRStorageTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CTRStorage *CTRStorageCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CTRStorage.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CTRStorage *CTRStorageTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CTRStorage.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CTRStorage *CTRStorageTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CTRStorage.Contract.contract.Transact(opts, method, params...)
}
