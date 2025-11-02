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

// TokenStorageMetaData contains all meta data concerning the TokenStorage contract.
var TokenStorageMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x60806040526008805460ff19169055348015601957600080fd5b50603f8060276000396000f3fe6080604052600080fdfea2646970667358221220843bb9cef6cac479c60fd1d556422b65fa5329144f9363a7af10b871ee01666664736f6c63430008110033",
}

// TokenStorageABI is the input ABI used to generate the binding from.
// Deprecated: Use TokenStorageMetaData.ABI instead.
var TokenStorageABI = TokenStorageMetaData.ABI

// TokenStorageBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TokenStorageMetaData.Bin instead.
var TokenStorageBin = TokenStorageMetaData.Bin

// DeployTokenStorage deploys a new Ethereum contract, binding an instance of TokenStorage to it.
func DeployTokenStorage(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *TokenStorage, error) {
	parsed, err := TokenStorageMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TokenStorageBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &TokenStorage{TokenStorageCaller: TokenStorageCaller{contract: contract}, TokenStorageTransactor: TokenStorageTransactor{contract: contract}, TokenStorageFilterer: TokenStorageFilterer{contract: contract}}, nil
}

// TokenStorage is an auto generated Go binding around an Ethereum contract.
type TokenStorage struct {
	TokenStorageCaller     // Read-only binding to the contract
	TokenStorageTransactor // Write-only binding to the contract
	TokenStorageFilterer   // Log filterer for contract events
}

// TokenStorageCaller is an auto generated read-only Go binding around an Ethereum contract.
type TokenStorageCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TokenStorageTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TokenStorageTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TokenStorageFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TokenStorageFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TokenStorageSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TokenStorageSession struct {
	Contract     *TokenStorage     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TokenStorageCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TokenStorageCallerSession struct {
	Contract *TokenStorageCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// TokenStorageTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TokenStorageTransactorSession struct {
	Contract     *TokenStorageTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// TokenStorageRaw is an auto generated low-level Go binding around an Ethereum contract.
type TokenStorageRaw struct {
	Contract *TokenStorage // Generic contract binding to access the raw methods on
}

// TokenStorageCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TokenStorageCallerRaw struct {
	Contract *TokenStorageCaller // Generic read-only contract binding to access the raw methods on
}

// TokenStorageTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TokenStorageTransactorRaw struct {
	Contract *TokenStorageTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTokenStorage creates a new instance of TokenStorage, bound to a specific deployed contract.
func NewTokenStorage(address common.Address, backend bind.ContractBackend) (*TokenStorage, error) {
	contract, err := bindTokenStorage(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TokenStorage{TokenStorageCaller: TokenStorageCaller{contract: contract}, TokenStorageTransactor: TokenStorageTransactor{contract: contract}, TokenStorageFilterer: TokenStorageFilterer{contract: contract}}, nil
}

// NewTokenStorageCaller creates a new read-only instance of TokenStorage, bound to a specific deployed contract.
func NewTokenStorageCaller(address common.Address, caller bind.ContractCaller) (*TokenStorageCaller, error) {
	contract, err := bindTokenStorage(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TokenStorageCaller{contract: contract}, nil
}

// NewTokenStorageTransactor creates a new write-only instance of TokenStorage, bound to a specific deployed contract.
func NewTokenStorageTransactor(address common.Address, transactor bind.ContractTransactor) (*TokenStorageTransactor, error) {
	contract, err := bindTokenStorage(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TokenStorageTransactor{contract: contract}, nil
}

// NewTokenStorageFilterer creates a new log filterer instance of TokenStorage, bound to a specific deployed contract.
func NewTokenStorageFilterer(address common.Address, filterer bind.ContractFilterer) (*TokenStorageFilterer, error) {
	contract, err := bindTokenStorage(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TokenStorageFilterer{contract: contract}, nil
}

// bindTokenStorage binds a generic wrapper to an already deployed contract.
func bindTokenStorage(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TokenStorageMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TokenStorage *TokenStorageRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TokenStorage.Contract.TokenStorageCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TokenStorage *TokenStorageRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TokenStorage.Contract.TokenStorageTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TokenStorage *TokenStorageRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TokenStorage.Contract.TokenStorageTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TokenStorage *TokenStorageCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TokenStorage.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TokenStorage *TokenStorageTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TokenStorage.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TokenStorage *TokenStorageTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TokenStorage.Contract.contract.Transact(opts, method, params...)
}
