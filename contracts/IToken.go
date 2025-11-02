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

// ITokenMetaData contains all meta data concerning the IToken contract.
var ITokenMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"_isFrozen\",\"type\":\"bool\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"AddressFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"ComplianceAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_identityRegistry\",\"type\":\"address\"}],\"name\":\"IdentityRegistryAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_lostWallet\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_newWallet\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_investorOnchainID\",\"type\":\"address\"}],\"name\":\"RecoverySuccess\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"TokensFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"TokensUnfrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"_newName\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"string\",\"name\":\"_newSymbol\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"_newDecimals\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"_newVersion\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_newOnchainID\",\"type\":\"address\"}],\"name\":\"UpdatedTokenInformation\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_userAddresses\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchBurn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_fromList\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"_toList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchForcedTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_userAddresses\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchFreezePartialTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_toList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchMint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_userAddresses\",\"type\":\"address[]\"},{\"internalType\":\"bool[]\",\"name\":\"_freeze\",\"type\":\"bool[]\"}],\"name\":\"batchSetAddressFrozen\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_toList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_userAddresses\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchUnfreezePartialTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"compliance\",\"outputs\":[{\"internalType\":\"contractIModularCompliance\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"forcedTransfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"freezePartialTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"getFrozenTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"identityRegistry\",\"outputs\":[{\"internalType\":\"contractIIdentityRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"isFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"onchainID\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_lostWallet\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_newWallet\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_investorOnchainID\",\"type\":\"address\"}],\"name\":\"recoveryAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_freeze\",\"type\":\"bool\"}],\"name\":\"setAddressFrozen\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_compliance\",\"type\":\"address\"}],\"name\":\"setCompliance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_identityRegistry\",\"type\":\"address\"}],\"name\":\"setIdentityRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"}],\"name\":\"setName\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_onchainID\",\"type\":\"address\"}],\"name\":\"setOnchainID\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_symbol\",\"type\":\"string\"}],\"name\":\"setSymbol\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"unfreezePartialTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// ITokenABI is the input ABI used to generate the binding from.
// Deprecated: Use ITokenMetaData.ABI instead.
var ITokenABI = ITokenMetaData.ABI

// IToken is an auto generated Go binding around an Ethereum contract.
type IToken struct {
	ITokenCaller     // Read-only binding to the contract
	ITokenTransactor // Write-only binding to the contract
	ITokenFilterer   // Log filterer for contract events
}

// ITokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type ITokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ITokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ITokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ITokenSession struct {
	Contract     *IToken           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ITokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ITokenCallerSession struct {
	Contract *ITokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// ITokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ITokenTransactorSession struct {
	Contract     *ITokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ITokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type ITokenRaw struct {
	Contract *IToken // Generic contract binding to access the raw methods on
}

// ITokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ITokenCallerRaw struct {
	Contract *ITokenCaller // Generic read-only contract binding to access the raw methods on
}

// ITokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ITokenTransactorRaw struct {
	Contract *ITokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIToken creates a new instance of IToken, bound to a specific deployed contract.
func NewIToken(address common.Address, backend bind.ContractBackend) (*IToken, error) {
	contract, err := bindIToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IToken{ITokenCaller: ITokenCaller{contract: contract}, ITokenTransactor: ITokenTransactor{contract: contract}, ITokenFilterer: ITokenFilterer{contract: contract}}, nil
}

// NewITokenCaller creates a new read-only instance of IToken, bound to a specific deployed contract.
func NewITokenCaller(address common.Address, caller bind.ContractCaller) (*ITokenCaller, error) {
	contract, err := bindIToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ITokenCaller{contract: contract}, nil
}

// NewITokenTransactor creates a new write-only instance of IToken, bound to a specific deployed contract.
func NewITokenTransactor(address common.Address, transactor bind.ContractTransactor) (*ITokenTransactor, error) {
	contract, err := bindIToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ITokenTransactor{contract: contract}, nil
}

// NewITokenFilterer creates a new log filterer instance of IToken, bound to a specific deployed contract.
func NewITokenFilterer(address common.Address, filterer bind.ContractFilterer) (*ITokenFilterer, error) {
	contract, err := bindIToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ITokenFilterer{contract: contract}, nil
}

// bindIToken binds a generic wrapper to an already deployed contract.
func bindIToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ITokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IToken *ITokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IToken.Contract.ITokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IToken *ITokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IToken.Contract.ITokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IToken *ITokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IToken.Contract.ITokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IToken *ITokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IToken *ITokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IToken *ITokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IToken.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_IToken *ITokenCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_IToken *ITokenSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _IToken.Contract.Allowance(&_IToken.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_IToken *ITokenCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _IToken.Contract.Allowance(&_IToken.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_IToken *ITokenCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_IToken *ITokenSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _IToken.Contract.BalanceOf(&_IToken.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_IToken *ITokenCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _IToken.Contract.BalanceOf(&_IToken.CallOpts, account)
}

// Compliance is a free data retrieval call binding the contract method 0x6290865d.
//
// Solidity: function compliance() view returns(address)
func (_IToken *ITokenCaller) Compliance(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "compliance")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Compliance is a free data retrieval call binding the contract method 0x6290865d.
//
// Solidity: function compliance() view returns(address)
func (_IToken *ITokenSession) Compliance() (common.Address, error) {
	return _IToken.Contract.Compliance(&_IToken.CallOpts)
}

// Compliance is a free data retrieval call binding the contract method 0x6290865d.
//
// Solidity: function compliance() view returns(address)
func (_IToken *ITokenCallerSession) Compliance() (common.Address, error) {
	return _IToken.Contract.Compliance(&_IToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_IToken *ITokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_IToken *ITokenSession) Decimals() (uint8, error) {
	return _IToken.Contract.Decimals(&_IToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_IToken *ITokenCallerSession) Decimals() (uint8, error) {
	return _IToken.Contract.Decimals(&_IToken.CallOpts)
}

// GetFrozenTokens is a free data retrieval call binding the contract method 0x158b1a57.
//
// Solidity: function getFrozenTokens(address _userAddress) view returns(uint256)
func (_IToken *ITokenCaller) GetFrozenTokens(opts *bind.CallOpts, _userAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "getFrozenTokens", _userAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFrozenTokens is a free data retrieval call binding the contract method 0x158b1a57.
//
// Solidity: function getFrozenTokens(address _userAddress) view returns(uint256)
func (_IToken *ITokenSession) GetFrozenTokens(_userAddress common.Address) (*big.Int, error) {
	return _IToken.Contract.GetFrozenTokens(&_IToken.CallOpts, _userAddress)
}

// GetFrozenTokens is a free data retrieval call binding the contract method 0x158b1a57.
//
// Solidity: function getFrozenTokens(address _userAddress) view returns(uint256)
func (_IToken *ITokenCallerSession) GetFrozenTokens(_userAddress common.Address) (*big.Int, error) {
	return _IToken.Contract.GetFrozenTokens(&_IToken.CallOpts, _userAddress)
}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_IToken *ITokenCaller) IdentityRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "identityRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_IToken *ITokenSession) IdentityRegistry() (common.Address, error) {
	return _IToken.Contract.IdentityRegistry(&_IToken.CallOpts)
}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_IToken *ITokenCallerSession) IdentityRegistry() (common.Address, error) {
	return _IToken.Contract.IdentityRegistry(&_IToken.CallOpts)
}

// IsFrozen is a free data retrieval call binding the contract method 0xe5839836.
//
// Solidity: function isFrozen(address _userAddress) view returns(bool)
func (_IToken *ITokenCaller) IsFrozen(opts *bind.CallOpts, _userAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "isFrozen", _userAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFrozen is a free data retrieval call binding the contract method 0xe5839836.
//
// Solidity: function isFrozen(address _userAddress) view returns(bool)
func (_IToken *ITokenSession) IsFrozen(_userAddress common.Address) (bool, error) {
	return _IToken.Contract.IsFrozen(&_IToken.CallOpts, _userAddress)
}

// IsFrozen is a free data retrieval call binding the contract method 0xe5839836.
//
// Solidity: function isFrozen(address _userAddress) view returns(bool)
func (_IToken *ITokenCallerSession) IsFrozen(_userAddress common.Address) (bool, error) {
	return _IToken.Contract.IsFrozen(&_IToken.CallOpts, _userAddress)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_IToken *ITokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_IToken *ITokenSession) Name() (string, error) {
	return _IToken.Contract.Name(&_IToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_IToken *ITokenCallerSession) Name() (string, error) {
	return _IToken.Contract.Name(&_IToken.CallOpts)
}

// OnchainID is a free data retrieval call binding the contract method 0xaba63705.
//
// Solidity: function onchainID() view returns(address)
func (_IToken *ITokenCaller) OnchainID(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "onchainID")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OnchainID is a free data retrieval call binding the contract method 0xaba63705.
//
// Solidity: function onchainID() view returns(address)
func (_IToken *ITokenSession) OnchainID() (common.Address, error) {
	return _IToken.Contract.OnchainID(&_IToken.CallOpts)
}

// OnchainID is a free data retrieval call binding the contract method 0xaba63705.
//
// Solidity: function onchainID() view returns(address)
func (_IToken *ITokenCallerSession) OnchainID() (common.Address, error) {
	return _IToken.Contract.OnchainID(&_IToken.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_IToken *ITokenCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_IToken *ITokenSession) Paused() (bool, error) {
	return _IToken.Contract.Paused(&_IToken.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_IToken *ITokenCallerSession) Paused() (bool, error) {
	return _IToken.Contract.Paused(&_IToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_IToken *ITokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_IToken *ITokenSession) Symbol() (string, error) {
	return _IToken.Contract.Symbol(&_IToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_IToken *ITokenCallerSession) Symbol() (string, error) {
	return _IToken.Contract.Symbol(&_IToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_IToken *ITokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_IToken *ITokenSession) TotalSupply() (*big.Int, error) {
	return _IToken.Contract.TotalSupply(&_IToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_IToken *ITokenCallerSession) TotalSupply() (*big.Int, error) {
	return _IToken.Contract.TotalSupply(&_IToken.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_IToken *ITokenCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _IToken.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_IToken *ITokenSession) Version() (string, error) {
	return _IToken.Contract.Version(&_IToken.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_IToken *ITokenCallerSession) Version() (string, error) {
	return _IToken.Contract.Version(&_IToken.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_IToken *ITokenTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_IToken *ITokenSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Approve(&_IToken.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_IToken *ITokenTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Approve(&_IToken.TransactOpts, spender, amount)
}

// BatchBurn is a paid mutator transaction binding the contract method 0x4a6cc677.
//
// Solidity: function batchBurn(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenTransactor) BatchBurn(opts *bind.TransactOpts, _userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "batchBurn", _userAddresses, _amounts)
}

// BatchBurn is a paid mutator transaction binding the contract method 0x4a6cc677.
//
// Solidity: function batchBurn(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenSession) BatchBurn(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchBurn(&_IToken.TransactOpts, _userAddresses, _amounts)
}

// BatchBurn is a paid mutator transaction binding the contract method 0x4a6cc677.
//
// Solidity: function batchBurn(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenTransactorSession) BatchBurn(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchBurn(&_IToken.TransactOpts, _userAddresses, _amounts)
}

// BatchForcedTransfer is a paid mutator transaction binding the contract method 0x42a47abc.
//
// Solidity: function batchForcedTransfer(address[] _fromList, address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenTransactor) BatchForcedTransfer(opts *bind.TransactOpts, _fromList []common.Address, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "batchForcedTransfer", _fromList, _toList, _amounts)
}

// BatchForcedTransfer is a paid mutator transaction binding the contract method 0x42a47abc.
//
// Solidity: function batchForcedTransfer(address[] _fromList, address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenSession) BatchForcedTransfer(_fromList []common.Address, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchForcedTransfer(&_IToken.TransactOpts, _fromList, _toList, _amounts)
}

// BatchForcedTransfer is a paid mutator transaction binding the contract method 0x42a47abc.
//
// Solidity: function batchForcedTransfer(address[] _fromList, address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenTransactorSession) BatchForcedTransfer(_fromList []common.Address, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchForcedTransfer(&_IToken.TransactOpts, _fromList, _toList, _amounts)
}

// BatchFreezePartialTokens is a paid mutator transaction binding the contract method 0xfc7e5fa8.
//
// Solidity: function batchFreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenTransactor) BatchFreezePartialTokens(opts *bind.TransactOpts, _userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "batchFreezePartialTokens", _userAddresses, _amounts)
}

// BatchFreezePartialTokens is a paid mutator transaction binding the contract method 0xfc7e5fa8.
//
// Solidity: function batchFreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenSession) BatchFreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchFreezePartialTokens(&_IToken.TransactOpts, _userAddresses, _amounts)
}

// BatchFreezePartialTokens is a paid mutator transaction binding the contract method 0xfc7e5fa8.
//
// Solidity: function batchFreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenTransactorSession) BatchFreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchFreezePartialTokens(&_IToken.TransactOpts, _userAddresses, _amounts)
}

// BatchMint is a paid mutator transaction binding the contract method 0x68573107.
//
// Solidity: function batchMint(address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenTransactor) BatchMint(opts *bind.TransactOpts, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "batchMint", _toList, _amounts)
}

// BatchMint is a paid mutator transaction binding the contract method 0x68573107.
//
// Solidity: function batchMint(address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenSession) BatchMint(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchMint(&_IToken.TransactOpts, _toList, _amounts)
}

// BatchMint is a paid mutator transaction binding the contract method 0x68573107.
//
// Solidity: function batchMint(address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenTransactorSession) BatchMint(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchMint(&_IToken.TransactOpts, _toList, _amounts)
}

// BatchSetAddressFrozen is a paid mutator transaction binding the contract method 0x1a7af379.
//
// Solidity: function batchSetAddressFrozen(address[] _userAddresses, bool[] _freeze) returns()
func (_IToken *ITokenTransactor) BatchSetAddressFrozen(opts *bind.TransactOpts, _userAddresses []common.Address, _freeze []bool) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "batchSetAddressFrozen", _userAddresses, _freeze)
}

// BatchSetAddressFrozen is a paid mutator transaction binding the contract method 0x1a7af379.
//
// Solidity: function batchSetAddressFrozen(address[] _userAddresses, bool[] _freeze) returns()
func (_IToken *ITokenSession) BatchSetAddressFrozen(_userAddresses []common.Address, _freeze []bool) (*types.Transaction, error) {
	return _IToken.Contract.BatchSetAddressFrozen(&_IToken.TransactOpts, _userAddresses, _freeze)
}

// BatchSetAddressFrozen is a paid mutator transaction binding the contract method 0x1a7af379.
//
// Solidity: function batchSetAddressFrozen(address[] _userAddresses, bool[] _freeze) returns()
func (_IToken *ITokenTransactorSession) BatchSetAddressFrozen(_userAddresses []common.Address, _freeze []bool) (*types.Transaction, error) {
	return _IToken.Contract.BatchSetAddressFrozen(&_IToken.TransactOpts, _userAddresses, _freeze)
}

// BatchTransfer is a paid mutator transaction binding the contract method 0x88d695b2.
//
// Solidity: function batchTransfer(address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenTransactor) BatchTransfer(opts *bind.TransactOpts, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "batchTransfer", _toList, _amounts)
}

// BatchTransfer is a paid mutator transaction binding the contract method 0x88d695b2.
//
// Solidity: function batchTransfer(address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenSession) BatchTransfer(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchTransfer(&_IToken.TransactOpts, _toList, _amounts)
}

// BatchTransfer is a paid mutator transaction binding the contract method 0x88d695b2.
//
// Solidity: function batchTransfer(address[] _toList, uint256[] _amounts) returns()
func (_IToken *ITokenTransactorSession) BatchTransfer(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchTransfer(&_IToken.TransactOpts, _toList, _amounts)
}

// BatchUnfreezePartialTokens is a paid mutator transaction binding the contract method 0x4710362d.
//
// Solidity: function batchUnfreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenTransactor) BatchUnfreezePartialTokens(opts *bind.TransactOpts, _userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "batchUnfreezePartialTokens", _userAddresses, _amounts)
}

// BatchUnfreezePartialTokens is a paid mutator transaction binding the contract method 0x4710362d.
//
// Solidity: function batchUnfreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenSession) BatchUnfreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchUnfreezePartialTokens(&_IToken.TransactOpts, _userAddresses, _amounts)
}

// BatchUnfreezePartialTokens is a paid mutator transaction binding the contract method 0x4710362d.
//
// Solidity: function batchUnfreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_IToken *ITokenTransactorSession) BatchUnfreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _IToken.Contract.BatchUnfreezePartialTokens(&_IToken.TransactOpts, _userAddresses, _amounts)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenTransactor) Burn(opts *bind.TransactOpts, _userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "burn", _userAddress, _amount)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenSession) Burn(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Burn(&_IToken.TransactOpts, _userAddress, _amount)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenTransactorSession) Burn(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Burn(&_IToken.TransactOpts, _userAddress, _amount)
}

// ForcedTransfer is a paid mutator transaction binding the contract method 0x9fc1d0e7.
//
// Solidity: function forcedTransfer(address _from, address _to, uint256 _amount) returns(bool)
func (_IToken *ITokenTransactor) ForcedTransfer(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "forcedTransfer", _from, _to, _amount)
}

// ForcedTransfer is a paid mutator transaction binding the contract method 0x9fc1d0e7.
//
// Solidity: function forcedTransfer(address _from, address _to, uint256 _amount) returns(bool)
func (_IToken *ITokenSession) ForcedTransfer(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.ForcedTransfer(&_IToken.TransactOpts, _from, _to, _amount)
}

// ForcedTransfer is a paid mutator transaction binding the contract method 0x9fc1d0e7.
//
// Solidity: function forcedTransfer(address _from, address _to, uint256 _amount) returns(bool)
func (_IToken *ITokenTransactorSession) ForcedTransfer(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.ForcedTransfer(&_IToken.TransactOpts, _from, _to, _amount)
}

// FreezePartialTokens is a paid mutator transaction binding the contract method 0x125c4a33.
//
// Solidity: function freezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenTransactor) FreezePartialTokens(opts *bind.TransactOpts, _userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "freezePartialTokens", _userAddress, _amount)
}

// FreezePartialTokens is a paid mutator transaction binding the contract method 0x125c4a33.
//
// Solidity: function freezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenSession) FreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.FreezePartialTokens(&_IToken.TransactOpts, _userAddress, _amount)
}

// FreezePartialTokens is a paid mutator transaction binding the contract method 0x125c4a33.
//
// Solidity: function freezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenTransactorSession) FreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.FreezePartialTokens(&_IToken.TransactOpts, _userAddress, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _to, uint256 _amount) returns()
func (_IToken *ITokenTransactor) Mint(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "mint", _to, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _to, uint256 _amount) returns()
func (_IToken *ITokenSession) Mint(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Mint(&_IToken.TransactOpts, _to, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _to, uint256 _amount) returns()
func (_IToken *ITokenTransactorSession) Mint(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Mint(&_IToken.TransactOpts, _to, _amount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_IToken *ITokenTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_IToken *ITokenSession) Pause() (*types.Transaction, error) {
	return _IToken.Contract.Pause(&_IToken.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_IToken *ITokenTransactorSession) Pause() (*types.Transaction, error) {
	return _IToken.Contract.Pause(&_IToken.TransactOpts)
}

// RecoveryAddress is a paid mutator transaction binding the contract method 0x9285948a.
//
// Solidity: function recoveryAddress(address _lostWallet, address _newWallet, address _investorOnchainID) returns(bool)
func (_IToken *ITokenTransactor) RecoveryAddress(opts *bind.TransactOpts, _lostWallet common.Address, _newWallet common.Address, _investorOnchainID common.Address) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "recoveryAddress", _lostWallet, _newWallet, _investorOnchainID)
}

// RecoveryAddress is a paid mutator transaction binding the contract method 0x9285948a.
//
// Solidity: function recoveryAddress(address _lostWallet, address _newWallet, address _investorOnchainID) returns(bool)
func (_IToken *ITokenSession) RecoveryAddress(_lostWallet common.Address, _newWallet common.Address, _investorOnchainID common.Address) (*types.Transaction, error) {
	return _IToken.Contract.RecoveryAddress(&_IToken.TransactOpts, _lostWallet, _newWallet, _investorOnchainID)
}

// RecoveryAddress is a paid mutator transaction binding the contract method 0x9285948a.
//
// Solidity: function recoveryAddress(address _lostWallet, address _newWallet, address _investorOnchainID) returns(bool)
func (_IToken *ITokenTransactorSession) RecoveryAddress(_lostWallet common.Address, _newWallet common.Address, _investorOnchainID common.Address) (*types.Transaction, error) {
	return _IToken.Contract.RecoveryAddress(&_IToken.TransactOpts, _lostWallet, _newWallet, _investorOnchainID)
}

// SetAddressFrozen is a paid mutator transaction binding the contract method 0xc69c09cf.
//
// Solidity: function setAddressFrozen(address _userAddress, bool _freeze) returns()
func (_IToken *ITokenTransactor) SetAddressFrozen(opts *bind.TransactOpts, _userAddress common.Address, _freeze bool) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "setAddressFrozen", _userAddress, _freeze)
}

// SetAddressFrozen is a paid mutator transaction binding the contract method 0xc69c09cf.
//
// Solidity: function setAddressFrozen(address _userAddress, bool _freeze) returns()
func (_IToken *ITokenSession) SetAddressFrozen(_userAddress common.Address, _freeze bool) (*types.Transaction, error) {
	return _IToken.Contract.SetAddressFrozen(&_IToken.TransactOpts, _userAddress, _freeze)
}

// SetAddressFrozen is a paid mutator transaction binding the contract method 0xc69c09cf.
//
// Solidity: function setAddressFrozen(address _userAddress, bool _freeze) returns()
func (_IToken *ITokenTransactorSession) SetAddressFrozen(_userAddress common.Address, _freeze bool) (*types.Transaction, error) {
	return _IToken.Contract.SetAddressFrozen(&_IToken.TransactOpts, _userAddress, _freeze)
}

// SetCompliance is a paid mutator transaction binding the contract method 0xf8981789.
//
// Solidity: function setCompliance(address _compliance) returns()
func (_IToken *ITokenTransactor) SetCompliance(opts *bind.TransactOpts, _compliance common.Address) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "setCompliance", _compliance)
}

// SetCompliance is a paid mutator transaction binding the contract method 0xf8981789.
//
// Solidity: function setCompliance(address _compliance) returns()
func (_IToken *ITokenSession) SetCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _IToken.Contract.SetCompliance(&_IToken.TransactOpts, _compliance)
}

// SetCompliance is a paid mutator transaction binding the contract method 0xf8981789.
//
// Solidity: function setCompliance(address _compliance) returns()
func (_IToken *ITokenTransactorSession) SetCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _IToken.Contract.SetCompliance(&_IToken.TransactOpts, _compliance)
}

// SetIdentityRegistry is a paid mutator transaction binding the contract method 0xcbf3f861.
//
// Solidity: function setIdentityRegistry(address _identityRegistry) returns()
func (_IToken *ITokenTransactor) SetIdentityRegistry(opts *bind.TransactOpts, _identityRegistry common.Address) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "setIdentityRegistry", _identityRegistry)
}

// SetIdentityRegistry is a paid mutator transaction binding the contract method 0xcbf3f861.
//
// Solidity: function setIdentityRegistry(address _identityRegistry) returns()
func (_IToken *ITokenSession) SetIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _IToken.Contract.SetIdentityRegistry(&_IToken.TransactOpts, _identityRegistry)
}

// SetIdentityRegistry is a paid mutator transaction binding the contract method 0xcbf3f861.
//
// Solidity: function setIdentityRegistry(address _identityRegistry) returns()
func (_IToken *ITokenTransactorSession) SetIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _IToken.Contract.SetIdentityRegistry(&_IToken.TransactOpts, _identityRegistry)
}

// SetName is a paid mutator transaction binding the contract method 0xc47f0027.
//
// Solidity: function setName(string _name) returns()
func (_IToken *ITokenTransactor) SetName(opts *bind.TransactOpts, _name string) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "setName", _name)
}

// SetName is a paid mutator transaction binding the contract method 0xc47f0027.
//
// Solidity: function setName(string _name) returns()
func (_IToken *ITokenSession) SetName(_name string) (*types.Transaction, error) {
	return _IToken.Contract.SetName(&_IToken.TransactOpts, _name)
}

// SetName is a paid mutator transaction binding the contract method 0xc47f0027.
//
// Solidity: function setName(string _name) returns()
func (_IToken *ITokenTransactorSession) SetName(_name string) (*types.Transaction, error) {
	return _IToken.Contract.SetName(&_IToken.TransactOpts, _name)
}

// SetOnchainID is a paid mutator transaction binding the contract method 0x3d1ddc5b.
//
// Solidity: function setOnchainID(address _onchainID) returns()
func (_IToken *ITokenTransactor) SetOnchainID(opts *bind.TransactOpts, _onchainID common.Address) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "setOnchainID", _onchainID)
}

// SetOnchainID is a paid mutator transaction binding the contract method 0x3d1ddc5b.
//
// Solidity: function setOnchainID(address _onchainID) returns()
func (_IToken *ITokenSession) SetOnchainID(_onchainID common.Address) (*types.Transaction, error) {
	return _IToken.Contract.SetOnchainID(&_IToken.TransactOpts, _onchainID)
}

// SetOnchainID is a paid mutator transaction binding the contract method 0x3d1ddc5b.
//
// Solidity: function setOnchainID(address _onchainID) returns()
func (_IToken *ITokenTransactorSession) SetOnchainID(_onchainID common.Address) (*types.Transaction, error) {
	return _IToken.Contract.SetOnchainID(&_IToken.TransactOpts, _onchainID)
}

// SetSymbol is a paid mutator transaction binding the contract method 0xb84c8246.
//
// Solidity: function setSymbol(string _symbol) returns()
func (_IToken *ITokenTransactor) SetSymbol(opts *bind.TransactOpts, _symbol string) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "setSymbol", _symbol)
}

// SetSymbol is a paid mutator transaction binding the contract method 0xb84c8246.
//
// Solidity: function setSymbol(string _symbol) returns()
func (_IToken *ITokenSession) SetSymbol(_symbol string) (*types.Transaction, error) {
	return _IToken.Contract.SetSymbol(&_IToken.TransactOpts, _symbol)
}

// SetSymbol is a paid mutator transaction binding the contract method 0xb84c8246.
//
// Solidity: function setSymbol(string _symbol) returns()
func (_IToken *ITokenTransactorSession) SetSymbol(_symbol string) (*types.Transaction, error) {
	return _IToken.Contract.SetSymbol(&_IToken.TransactOpts, _symbol)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_IToken *ITokenTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_IToken *ITokenSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Transfer(&_IToken.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_IToken *ITokenTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.Transfer(&_IToken.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_IToken *ITokenTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_IToken *ITokenSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.TransferFrom(&_IToken.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_IToken *ITokenTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.TransferFrom(&_IToken.TransactOpts, from, to, amount)
}

// UnfreezePartialTokens is a paid mutator transaction binding the contract method 0x1fe56f7d.
//
// Solidity: function unfreezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenTransactor) UnfreezePartialTokens(opts *bind.TransactOpts, _userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "unfreezePartialTokens", _userAddress, _amount)
}

// UnfreezePartialTokens is a paid mutator transaction binding the contract method 0x1fe56f7d.
//
// Solidity: function unfreezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenSession) UnfreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.UnfreezePartialTokens(&_IToken.TransactOpts, _userAddress, _amount)
}

// UnfreezePartialTokens is a paid mutator transaction binding the contract method 0x1fe56f7d.
//
// Solidity: function unfreezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_IToken *ITokenTransactorSession) UnfreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _IToken.Contract.UnfreezePartialTokens(&_IToken.TransactOpts, _userAddress, _amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_IToken *ITokenTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IToken.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_IToken *ITokenSession) Unpause() (*types.Transaction, error) {
	return _IToken.Contract.Unpause(&_IToken.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_IToken *ITokenTransactorSession) Unpause() (*types.Transaction, error) {
	return _IToken.Contract.Unpause(&_IToken.TransactOpts)
}

// ITokenAddressFrozenIterator is returned from FilterAddressFrozen and is used to iterate over the raw logs and unpacked data for AddressFrozen events raised by the IToken contract.
type ITokenAddressFrozenIterator struct {
	Event *ITokenAddressFrozen // Event containing the contract specifics and raw log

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
func (it *ITokenAddressFrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenAddressFrozen)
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
		it.Event = new(ITokenAddressFrozen)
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
func (it *ITokenAddressFrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenAddressFrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenAddressFrozen represents a AddressFrozen event raised by the IToken contract.
type ITokenAddressFrozen struct {
	UserAddress common.Address
	IsFrozen    bool
	Owner       common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAddressFrozen is a free log retrieval operation binding the contract event 0x7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f436.
//
// Solidity: event AddressFrozen(address indexed _userAddress, bool indexed _isFrozen, address indexed _owner)
func (_IToken *ITokenFilterer) FilterAddressFrozen(opts *bind.FilterOpts, _userAddress []common.Address, _isFrozen []bool, _owner []common.Address) (*ITokenAddressFrozenIterator, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}
	var _isFrozenRule []interface{}
	for _, _isFrozenItem := range _isFrozen {
		_isFrozenRule = append(_isFrozenRule, _isFrozenItem)
	}
	var _ownerRule []interface{}
	for _, _ownerItem := range _owner {
		_ownerRule = append(_ownerRule, _ownerItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "AddressFrozen", _userAddressRule, _isFrozenRule, _ownerRule)
	if err != nil {
		return nil, err
	}
	return &ITokenAddressFrozenIterator{contract: _IToken.contract, event: "AddressFrozen", logs: logs, sub: sub}, nil
}

// WatchAddressFrozen is a free log subscription operation binding the contract event 0x7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f436.
//
// Solidity: event AddressFrozen(address indexed _userAddress, bool indexed _isFrozen, address indexed _owner)
func (_IToken *ITokenFilterer) WatchAddressFrozen(opts *bind.WatchOpts, sink chan<- *ITokenAddressFrozen, _userAddress []common.Address, _isFrozen []bool, _owner []common.Address) (event.Subscription, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}
	var _isFrozenRule []interface{}
	for _, _isFrozenItem := range _isFrozen {
		_isFrozenRule = append(_isFrozenRule, _isFrozenItem)
	}
	var _ownerRule []interface{}
	for _, _ownerItem := range _owner {
		_ownerRule = append(_ownerRule, _ownerItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "AddressFrozen", _userAddressRule, _isFrozenRule, _ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenAddressFrozen)
				if err := _IToken.contract.UnpackLog(event, "AddressFrozen", log); err != nil {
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

// ParseAddressFrozen is a log parse operation binding the contract event 0x7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f436.
//
// Solidity: event AddressFrozen(address indexed _userAddress, bool indexed _isFrozen, address indexed _owner)
func (_IToken *ITokenFilterer) ParseAddressFrozen(log types.Log) (*ITokenAddressFrozen, error) {
	event := new(ITokenAddressFrozen)
	if err := _IToken.contract.UnpackLog(event, "AddressFrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the IToken contract.
type ITokenApprovalIterator struct {
	Event *ITokenApproval // Event containing the contract specifics and raw log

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
func (it *ITokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenApproval)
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
		it.Event = new(ITokenApproval)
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
func (it *ITokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenApproval represents a Approval event raised by the IToken contract.
type ITokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_IToken *ITokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*ITokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &ITokenApprovalIterator{contract: _IToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_IToken *ITokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *ITokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenApproval)
				if err := _IToken.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_IToken *ITokenFilterer) ParseApproval(log types.Log) (*ITokenApproval, error) {
	event := new(ITokenApproval)
	if err := _IToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenComplianceAddedIterator is returned from FilterComplianceAdded and is used to iterate over the raw logs and unpacked data for ComplianceAdded events raised by the IToken contract.
type ITokenComplianceAddedIterator struct {
	Event *ITokenComplianceAdded // Event containing the contract specifics and raw log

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
func (it *ITokenComplianceAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenComplianceAdded)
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
		it.Event = new(ITokenComplianceAdded)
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
func (it *ITokenComplianceAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenComplianceAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenComplianceAdded represents a ComplianceAdded event raised by the IToken contract.
type ITokenComplianceAdded struct {
	Compliance common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterComplianceAdded is a free log retrieval operation binding the contract event 0x7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b6.
//
// Solidity: event ComplianceAdded(address indexed _compliance)
func (_IToken *ITokenFilterer) FilterComplianceAdded(opts *bind.FilterOpts, _compliance []common.Address) (*ITokenComplianceAddedIterator, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "ComplianceAdded", _complianceRule)
	if err != nil {
		return nil, err
	}
	return &ITokenComplianceAddedIterator{contract: _IToken.contract, event: "ComplianceAdded", logs: logs, sub: sub}, nil
}

// WatchComplianceAdded is a free log subscription operation binding the contract event 0x7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b6.
//
// Solidity: event ComplianceAdded(address indexed _compliance)
func (_IToken *ITokenFilterer) WatchComplianceAdded(opts *bind.WatchOpts, sink chan<- *ITokenComplianceAdded, _compliance []common.Address) (event.Subscription, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "ComplianceAdded", _complianceRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenComplianceAdded)
				if err := _IToken.contract.UnpackLog(event, "ComplianceAdded", log); err != nil {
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

// ParseComplianceAdded is a log parse operation binding the contract event 0x7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b6.
//
// Solidity: event ComplianceAdded(address indexed _compliance)
func (_IToken *ITokenFilterer) ParseComplianceAdded(log types.Log) (*ITokenComplianceAdded, error) {
	event := new(ITokenComplianceAdded)
	if err := _IToken.contract.UnpackLog(event, "ComplianceAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenIdentityRegistryAddedIterator is returned from FilterIdentityRegistryAdded and is used to iterate over the raw logs and unpacked data for IdentityRegistryAdded events raised by the IToken contract.
type ITokenIdentityRegistryAddedIterator struct {
	Event *ITokenIdentityRegistryAdded // Event containing the contract specifics and raw log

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
func (it *ITokenIdentityRegistryAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenIdentityRegistryAdded)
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
		it.Event = new(ITokenIdentityRegistryAdded)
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
func (it *ITokenIdentityRegistryAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenIdentityRegistryAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenIdentityRegistryAdded represents a IdentityRegistryAdded event raised by the IToken contract.
type ITokenIdentityRegistryAdded struct {
	IdentityRegistry common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterIdentityRegistryAdded is a free log retrieval operation binding the contract event 0xd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c.
//
// Solidity: event IdentityRegistryAdded(address indexed _identityRegistry)
func (_IToken *ITokenFilterer) FilterIdentityRegistryAdded(opts *bind.FilterOpts, _identityRegistry []common.Address) (*ITokenIdentityRegistryAddedIterator, error) {

	var _identityRegistryRule []interface{}
	for _, _identityRegistryItem := range _identityRegistry {
		_identityRegistryRule = append(_identityRegistryRule, _identityRegistryItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "IdentityRegistryAdded", _identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return &ITokenIdentityRegistryAddedIterator{contract: _IToken.contract, event: "IdentityRegistryAdded", logs: logs, sub: sub}, nil
}

// WatchIdentityRegistryAdded is a free log subscription operation binding the contract event 0xd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c.
//
// Solidity: event IdentityRegistryAdded(address indexed _identityRegistry)
func (_IToken *ITokenFilterer) WatchIdentityRegistryAdded(opts *bind.WatchOpts, sink chan<- *ITokenIdentityRegistryAdded, _identityRegistry []common.Address) (event.Subscription, error) {

	var _identityRegistryRule []interface{}
	for _, _identityRegistryItem := range _identityRegistry {
		_identityRegistryRule = append(_identityRegistryRule, _identityRegistryItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "IdentityRegistryAdded", _identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenIdentityRegistryAdded)
				if err := _IToken.contract.UnpackLog(event, "IdentityRegistryAdded", log); err != nil {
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

// ParseIdentityRegistryAdded is a log parse operation binding the contract event 0xd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c.
//
// Solidity: event IdentityRegistryAdded(address indexed _identityRegistry)
func (_IToken *ITokenFilterer) ParseIdentityRegistryAdded(log types.Log) (*ITokenIdentityRegistryAdded, error) {
	event := new(ITokenIdentityRegistryAdded)
	if err := _IToken.contract.UnpackLog(event, "IdentityRegistryAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the IToken contract.
type ITokenPausedIterator struct {
	Event *ITokenPaused // Event containing the contract specifics and raw log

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
func (it *ITokenPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenPaused)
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
		it.Event = new(ITokenPaused)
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
func (it *ITokenPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenPaused represents a Paused event raised by the IToken contract.
type ITokenPaused struct {
	UserAddress common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address _userAddress)
func (_IToken *ITokenFilterer) FilterPaused(opts *bind.FilterOpts) (*ITokenPausedIterator, error) {

	logs, sub, err := _IToken.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &ITokenPausedIterator{contract: _IToken.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address _userAddress)
func (_IToken *ITokenFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *ITokenPaused) (event.Subscription, error) {

	logs, sub, err := _IToken.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenPaused)
				if err := _IToken.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address _userAddress)
func (_IToken *ITokenFilterer) ParsePaused(log types.Log) (*ITokenPaused, error) {
	event := new(ITokenPaused)
	if err := _IToken.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenRecoverySuccessIterator is returned from FilterRecoverySuccess and is used to iterate over the raw logs and unpacked data for RecoverySuccess events raised by the IToken contract.
type ITokenRecoverySuccessIterator struct {
	Event *ITokenRecoverySuccess // Event containing the contract specifics and raw log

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
func (it *ITokenRecoverySuccessIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenRecoverySuccess)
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
		it.Event = new(ITokenRecoverySuccess)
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
func (it *ITokenRecoverySuccessIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenRecoverySuccessIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenRecoverySuccess represents a RecoverySuccess event raised by the IToken contract.
type ITokenRecoverySuccess struct {
	LostWallet        common.Address
	NewWallet         common.Address
	InvestorOnchainID common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRecoverySuccess is a free log retrieval operation binding the contract event 0xf0c9129a94f30f1caaceb63e44b9811d0a3edf1d6c23757f346093af5553fed0.
//
// Solidity: event RecoverySuccess(address indexed _lostWallet, address indexed _newWallet, address indexed _investorOnchainID)
func (_IToken *ITokenFilterer) FilterRecoverySuccess(opts *bind.FilterOpts, _lostWallet []common.Address, _newWallet []common.Address, _investorOnchainID []common.Address) (*ITokenRecoverySuccessIterator, error) {

	var _lostWalletRule []interface{}
	for _, _lostWalletItem := range _lostWallet {
		_lostWalletRule = append(_lostWalletRule, _lostWalletItem)
	}
	var _newWalletRule []interface{}
	for _, _newWalletItem := range _newWallet {
		_newWalletRule = append(_newWalletRule, _newWalletItem)
	}
	var _investorOnchainIDRule []interface{}
	for _, _investorOnchainIDItem := range _investorOnchainID {
		_investorOnchainIDRule = append(_investorOnchainIDRule, _investorOnchainIDItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "RecoverySuccess", _lostWalletRule, _newWalletRule, _investorOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return &ITokenRecoverySuccessIterator{contract: _IToken.contract, event: "RecoverySuccess", logs: logs, sub: sub}, nil
}

// WatchRecoverySuccess is a free log subscription operation binding the contract event 0xf0c9129a94f30f1caaceb63e44b9811d0a3edf1d6c23757f346093af5553fed0.
//
// Solidity: event RecoverySuccess(address indexed _lostWallet, address indexed _newWallet, address indexed _investorOnchainID)
func (_IToken *ITokenFilterer) WatchRecoverySuccess(opts *bind.WatchOpts, sink chan<- *ITokenRecoverySuccess, _lostWallet []common.Address, _newWallet []common.Address, _investorOnchainID []common.Address) (event.Subscription, error) {

	var _lostWalletRule []interface{}
	for _, _lostWalletItem := range _lostWallet {
		_lostWalletRule = append(_lostWalletRule, _lostWalletItem)
	}
	var _newWalletRule []interface{}
	for _, _newWalletItem := range _newWallet {
		_newWalletRule = append(_newWalletRule, _newWalletItem)
	}
	var _investorOnchainIDRule []interface{}
	for _, _investorOnchainIDItem := range _investorOnchainID {
		_investorOnchainIDRule = append(_investorOnchainIDRule, _investorOnchainIDItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "RecoverySuccess", _lostWalletRule, _newWalletRule, _investorOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenRecoverySuccess)
				if err := _IToken.contract.UnpackLog(event, "RecoverySuccess", log); err != nil {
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

// ParseRecoverySuccess is a log parse operation binding the contract event 0xf0c9129a94f30f1caaceb63e44b9811d0a3edf1d6c23757f346093af5553fed0.
//
// Solidity: event RecoverySuccess(address indexed _lostWallet, address indexed _newWallet, address indexed _investorOnchainID)
func (_IToken *ITokenFilterer) ParseRecoverySuccess(log types.Log) (*ITokenRecoverySuccess, error) {
	event := new(ITokenRecoverySuccess)
	if err := _IToken.contract.UnpackLog(event, "RecoverySuccess", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenTokensFrozenIterator is returned from FilterTokensFrozen and is used to iterate over the raw logs and unpacked data for TokensFrozen events raised by the IToken contract.
type ITokenTokensFrozenIterator struct {
	Event *ITokenTokensFrozen // Event containing the contract specifics and raw log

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
func (it *ITokenTokensFrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenTokensFrozen)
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
		it.Event = new(ITokenTokensFrozen)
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
func (it *ITokenTokensFrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenTokensFrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenTokensFrozen represents a TokensFrozen event raised by the IToken contract.
type ITokenTokensFrozen struct {
	UserAddress common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTokensFrozen is a free log retrieval operation binding the contract event 0xa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a45.
//
// Solidity: event TokensFrozen(address indexed _userAddress, uint256 _amount)
func (_IToken *ITokenFilterer) FilterTokensFrozen(opts *bind.FilterOpts, _userAddress []common.Address) (*ITokenTokensFrozenIterator, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "TokensFrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return &ITokenTokensFrozenIterator{contract: _IToken.contract, event: "TokensFrozen", logs: logs, sub: sub}, nil
}

// WatchTokensFrozen is a free log subscription operation binding the contract event 0xa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a45.
//
// Solidity: event TokensFrozen(address indexed _userAddress, uint256 _amount)
func (_IToken *ITokenFilterer) WatchTokensFrozen(opts *bind.WatchOpts, sink chan<- *ITokenTokensFrozen, _userAddress []common.Address) (event.Subscription, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "TokensFrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenTokensFrozen)
				if err := _IToken.contract.UnpackLog(event, "TokensFrozen", log); err != nil {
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

// ParseTokensFrozen is a log parse operation binding the contract event 0xa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a45.
//
// Solidity: event TokensFrozen(address indexed _userAddress, uint256 _amount)
func (_IToken *ITokenFilterer) ParseTokensFrozen(log types.Log) (*ITokenTokensFrozen, error) {
	event := new(ITokenTokensFrozen)
	if err := _IToken.contract.UnpackLog(event, "TokensFrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenTokensUnfrozenIterator is returned from FilterTokensUnfrozen and is used to iterate over the raw logs and unpacked data for TokensUnfrozen events raised by the IToken contract.
type ITokenTokensUnfrozenIterator struct {
	Event *ITokenTokensUnfrozen // Event containing the contract specifics and raw log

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
func (it *ITokenTokensUnfrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenTokensUnfrozen)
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
		it.Event = new(ITokenTokensUnfrozen)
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
func (it *ITokenTokensUnfrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenTokensUnfrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenTokensUnfrozen represents a TokensUnfrozen event raised by the IToken contract.
type ITokenTokensUnfrozen struct {
	UserAddress common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTokensUnfrozen is a free log retrieval operation binding the contract event 0x9bed35cb62ad0dba04f9d5bfee4b5bc91443e77da8a65c4c84834c51bb08b0d6.
//
// Solidity: event TokensUnfrozen(address indexed _userAddress, uint256 _amount)
func (_IToken *ITokenFilterer) FilterTokensUnfrozen(opts *bind.FilterOpts, _userAddress []common.Address) (*ITokenTokensUnfrozenIterator, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "TokensUnfrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return &ITokenTokensUnfrozenIterator{contract: _IToken.contract, event: "TokensUnfrozen", logs: logs, sub: sub}, nil
}

// WatchTokensUnfrozen is a free log subscription operation binding the contract event 0x9bed35cb62ad0dba04f9d5bfee4b5bc91443e77da8a65c4c84834c51bb08b0d6.
//
// Solidity: event TokensUnfrozen(address indexed _userAddress, uint256 _amount)
func (_IToken *ITokenFilterer) WatchTokensUnfrozen(opts *bind.WatchOpts, sink chan<- *ITokenTokensUnfrozen, _userAddress []common.Address) (event.Subscription, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "TokensUnfrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenTokensUnfrozen)
				if err := _IToken.contract.UnpackLog(event, "TokensUnfrozen", log); err != nil {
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

// ParseTokensUnfrozen is a log parse operation binding the contract event 0x9bed35cb62ad0dba04f9d5bfee4b5bc91443e77da8a65c4c84834c51bb08b0d6.
//
// Solidity: event TokensUnfrozen(address indexed _userAddress, uint256 _amount)
func (_IToken *ITokenFilterer) ParseTokensUnfrozen(log types.Log) (*ITokenTokensUnfrozen, error) {
	event := new(ITokenTokensUnfrozen)
	if err := _IToken.contract.UnpackLog(event, "TokensUnfrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the IToken contract.
type ITokenTransferIterator struct {
	Event *ITokenTransfer // Event containing the contract specifics and raw log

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
func (it *ITokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenTransfer)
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
		it.Event = new(ITokenTransfer)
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
func (it *ITokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenTransfer represents a Transfer event raised by the IToken contract.
type ITokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_IToken *ITokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*ITokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &ITokenTransferIterator{contract: _IToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_IToken *ITokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *ITokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenTransfer)
				if err := _IToken.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_IToken *ITokenFilterer) ParseTransfer(log types.Log) (*ITokenTransfer, error) {
	event := new(ITokenTransfer)
	if err := _IToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the IToken contract.
type ITokenUnpausedIterator struct {
	Event *ITokenUnpaused // Event containing the contract specifics and raw log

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
func (it *ITokenUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenUnpaused)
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
		it.Event = new(ITokenUnpaused)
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
func (it *ITokenUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenUnpaused represents a Unpaused event raised by the IToken contract.
type ITokenUnpaused struct {
	UserAddress common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address _userAddress)
func (_IToken *ITokenFilterer) FilterUnpaused(opts *bind.FilterOpts) (*ITokenUnpausedIterator, error) {

	logs, sub, err := _IToken.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &ITokenUnpausedIterator{contract: _IToken.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address _userAddress)
func (_IToken *ITokenFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *ITokenUnpaused) (event.Subscription, error) {

	logs, sub, err := _IToken.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenUnpaused)
				if err := _IToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address _userAddress)
func (_IToken *ITokenFilterer) ParseUnpaused(log types.Log) (*ITokenUnpaused, error) {
	event := new(ITokenUnpaused)
	if err := _IToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITokenUpdatedTokenInformationIterator is returned from FilterUpdatedTokenInformation and is used to iterate over the raw logs and unpacked data for UpdatedTokenInformation events raised by the IToken contract.
type ITokenUpdatedTokenInformationIterator struct {
	Event *ITokenUpdatedTokenInformation // Event containing the contract specifics and raw log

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
func (it *ITokenUpdatedTokenInformationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITokenUpdatedTokenInformation)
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
		it.Event = new(ITokenUpdatedTokenInformation)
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
func (it *ITokenUpdatedTokenInformationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITokenUpdatedTokenInformationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITokenUpdatedTokenInformation represents a UpdatedTokenInformation event raised by the IToken contract.
type ITokenUpdatedTokenInformation struct {
	NewName      common.Hash
	NewSymbol    common.Hash
	NewDecimals  uint8
	NewVersion   string
	NewOnchainID common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUpdatedTokenInformation is a free log retrieval operation binding the contract event 0x6a1105ac8148a3c319adbc369f9072573e8a11d3a3d195e067e7c40767ec54d1.
//
// Solidity: event UpdatedTokenInformation(string indexed _newName, string indexed _newSymbol, uint8 _newDecimals, string _newVersion, address indexed _newOnchainID)
func (_IToken *ITokenFilterer) FilterUpdatedTokenInformation(opts *bind.FilterOpts, _newName []string, _newSymbol []string, _newOnchainID []common.Address) (*ITokenUpdatedTokenInformationIterator, error) {

	var _newNameRule []interface{}
	for _, _newNameItem := range _newName {
		_newNameRule = append(_newNameRule, _newNameItem)
	}
	var _newSymbolRule []interface{}
	for _, _newSymbolItem := range _newSymbol {
		_newSymbolRule = append(_newSymbolRule, _newSymbolItem)
	}

	var _newOnchainIDRule []interface{}
	for _, _newOnchainIDItem := range _newOnchainID {
		_newOnchainIDRule = append(_newOnchainIDRule, _newOnchainIDItem)
	}

	logs, sub, err := _IToken.contract.FilterLogs(opts, "UpdatedTokenInformation", _newNameRule, _newSymbolRule, _newOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return &ITokenUpdatedTokenInformationIterator{contract: _IToken.contract, event: "UpdatedTokenInformation", logs: logs, sub: sub}, nil
}

// WatchUpdatedTokenInformation is a free log subscription operation binding the contract event 0x6a1105ac8148a3c319adbc369f9072573e8a11d3a3d195e067e7c40767ec54d1.
//
// Solidity: event UpdatedTokenInformation(string indexed _newName, string indexed _newSymbol, uint8 _newDecimals, string _newVersion, address indexed _newOnchainID)
func (_IToken *ITokenFilterer) WatchUpdatedTokenInformation(opts *bind.WatchOpts, sink chan<- *ITokenUpdatedTokenInformation, _newName []string, _newSymbol []string, _newOnchainID []common.Address) (event.Subscription, error) {

	var _newNameRule []interface{}
	for _, _newNameItem := range _newName {
		_newNameRule = append(_newNameRule, _newNameItem)
	}
	var _newSymbolRule []interface{}
	for _, _newSymbolItem := range _newSymbol {
		_newSymbolRule = append(_newSymbolRule, _newSymbolItem)
	}

	var _newOnchainIDRule []interface{}
	for _, _newOnchainIDItem := range _newOnchainID {
		_newOnchainIDRule = append(_newOnchainIDRule, _newOnchainIDItem)
	}

	logs, sub, err := _IToken.contract.WatchLogs(opts, "UpdatedTokenInformation", _newNameRule, _newSymbolRule, _newOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITokenUpdatedTokenInformation)
				if err := _IToken.contract.UnpackLog(event, "UpdatedTokenInformation", log); err != nil {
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

// ParseUpdatedTokenInformation is a log parse operation binding the contract event 0x6a1105ac8148a3c319adbc369f9072573e8a11d3a3d195e067e7c40767ec54d1.
//
// Solidity: event UpdatedTokenInformation(string indexed _newName, string indexed _newSymbol, uint8 _newDecimals, string _newVersion, address indexed _newOnchainID)
func (_IToken *ITokenFilterer) ParseUpdatedTokenInformation(log types.Log) (*ITokenUpdatedTokenInformation, error) {
	event := new(ITokenUpdatedTokenInformation)
	if err := _IToken.contract.UnpackLog(event, "UpdatedTokenInformation", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
