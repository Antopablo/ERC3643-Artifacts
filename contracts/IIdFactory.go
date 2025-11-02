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

// IIdFactoryMetaData contains all meta data concerning the IIdFactory contract.
var IIdFactoryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"}],\"name\":\"Deployed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"}],\"name\":\"TokenFactoryAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"}],\"name\":\"TokenFactoryRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"identity\",\"type\":\"address\"}],\"name\":\"TokenLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"wallet\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"identity\",\"type\":\"address\"}],\"name\":\"WalletLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"wallet\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"identity\",\"type\":\"address\"}],\"name\":\"WalletUnlinked\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"}],\"name\":\"addTokenFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wallet\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_salt\",\"type\":\"string\"}],\"name\":\"createIdentity\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wallet\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_salt\",\"type\":\"string\"},{\"internalType\":\"bytes32[]\",\"name\":\"_managementKeys\",\"type\":\"bytes32[]\"}],\"name\":\"createIdentityWithManagementKeys\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenOwner\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_salt\",\"type\":\"string\"}],\"name\":\"createTokenIdentity\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wallet\",\"type\":\"address\"}],\"name\":\"getIdentity\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_identity\",\"type\":\"address\"}],\"name\":\"getToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_identity\",\"type\":\"address\"}],\"name\":\"getWallets\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"implementationAuthority\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_salt\",\"type\":\"string\"}],\"name\":\"isSaltTaken\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"}],\"name\":\"isTokenFactory\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newWallet\",\"type\":\"address\"}],\"name\":\"linkWallet\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"}],\"name\":\"removeTokenFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_oldWallet\",\"type\":\"address\"}],\"name\":\"unlinkWallet\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IIdFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use IIdFactoryMetaData.ABI instead.
var IIdFactoryABI = IIdFactoryMetaData.ABI

// IIdFactory is an auto generated Go binding around an Ethereum contract.
type IIdFactory struct {
	IIdFactoryCaller     // Read-only binding to the contract
	IIdFactoryTransactor // Write-only binding to the contract
	IIdFactoryFilterer   // Log filterer for contract events
}

// IIdFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IIdFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IIdFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IIdFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IIdFactorySession struct {
	Contract     *IIdFactory       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IIdFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IIdFactoryCallerSession struct {
	Contract *IIdFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// IIdFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IIdFactoryTransactorSession struct {
	Contract     *IIdFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// IIdFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IIdFactoryRaw struct {
	Contract *IIdFactory // Generic contract binding to access the raw methods on
}

// IIdFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IIdFactoryCallerRaw struct {
	Contract *IIdFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// IIdFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IIdFactoryTransactorRaw struct {
	Contract *IIdFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIIdFactory creates a new instance of IIdFactory, bound to a specific deployed contract.
func NewIIdFactory(address common.Address, backend bind.ContractBackend) (*IIdFactory, error) {
	contract, err := bindIIdFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IIdFactory{IIdFactoryCaller: IIdFactoryCaller{contract: contract}, IIdFactoryTransactor: IIdFactoryTransactor{contract: contract}, IIdFactoryFilterer: IIdFactoryFilterer{contract: contract}}, nil
}

// NewIIdFactoryCaller creates a new read-only instance of IIdFactory, bound to a specific deployed contract.
func NewIIdFactoryCaller(address common.Address, caller bind.ContractCaller) (*IIdFactoryCaller, error) {
	contract, err := bindIIdFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryCaller{contract: contract}, nil
}

// NewIIdFactoryTransactor creates a new write-only instance of IIdFactory, bound to a specific deployed contract.
func NewIIdFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*IIdFactoryTransactor, error) {
	contract, err := bindIIdFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryTransactor{contract: contract}, nil
}

// NewIIdFactoryFilterer creates a new log filterer instance of IIdFactory, bound to a specific deployed contract.
func NewIIdFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*IIdFactoryFilterer, error) {
	contract, err := bindIIdFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryFilterer{contract: contract}, nil
}

// bindIIdFactory binds a generic wrapper to an already deployed contract.
func bindIIdFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IIdFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIdFactory *IIdFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIdFactory.Contract.IIdFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIdFactory *IIdFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIdFactory.Contract.IIdFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIdFactory *IIdFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIdFactory.Contract.IIdFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIdFactory *IIdFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIdFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIdFactory *IIdFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIdFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIdFactory *IIdFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIdFactory.Contract.contract.Transact(opts, method, params...)
}

// GetIdentity is a free data retrieval call binding the contract method 0x2fea7b81.
//
// Solidity: function getIdentity(address _wallet) view returns(address)
func (_IIdFactory *IIdFactoryCaller) GetIdentity(opts *bind.CallOpts, _wallet common.Address) (common.Address, error) {
	var out []interface{}
	err := _IIdFactory.contract.Call(opts, &out, "getIdentity", _wallet)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetIdentity is a free data retrieval call binding the contract method 0x2fea7b81.
//
// Solidity: function getIdentity(address _wallet) view returns(address)
func (_IIdFactory *IIdFactorySession) GetIdentity(_wallet common.Address) (common.Address, error) {
	return _IIdFactory.Contract.GetIdentity(&_IIdFactory.CallOpts, _wallet)
}

// GetIdentity is a free data retrieval call binding the contract method 0x2fea7b81.
//
// Solidity: function getIdentity(address _wallet) view returns(address)
func (_IIdFactory *IIdFactoryCallerSession) GetIdentity(_wallet common.Address) (common.Address, error) {
	return _IIdFactory.Contract.GetIdentity(&_IIdFactory.CallOpts, _wallet)
}

// GetToken is a free data retrieval call binding the contract method 0x59770438.
//
// Solidity: function getToken(address _identity) view returns(address)
func (_IIdFactory *IIdFactoryCaller) GetToken(opts *bind.CallOpts, _identity common.Address) (common.Address, error) {
	var out []interface{}
	err := _IIdFactory.contract.Call(opts, &out, "getToken", _identity)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetToken is a free data retrieval call binding the contract method 0x59770438.
//
// Solidity: function getToken(address _identity) view returns(address)
func (_IIdFactory *IIdFactorySession) GetToken(_identity common.Address) (common.Address, error) {
	return _IIdFactory.Contract.GetToken(&_IIdFactory.CallOpts, _identity)
}

// GetToken is a free data retrieval call binding the contract method 0x59770438.
//
// Solidity: function getToken(address _identity) view returns(address)
func (_IIdFactory *IIdFactoryCallerSession) GetToken(_identity common.Address) (common.Address, error) {
	return _IIdFactory.Contract.GetToken(&_IIdFactory.CallOpts, _identity)
}

// GetWallets is a free data retrieval call binding the contract method 0x422c29a4.
//
// Solidity: function getWallets(address _identity) view returns(address[])
func (_IIdFactory *IIdFactoryCaller) GetWallets(opts *bind.CallOpts, _identity common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _IIdFactory.contract.Call(opts, &out, "getWallets", _identity)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetWallets is a free data retrieval call binding the contract method 0x422c29a4.
//
// Solidity: function getWallets(address _identity) view returns(address[])
func (_IIdFactory *IIdFactorySession) GetWallets(_identity common.Address) ([]common.Address, error) {
	return _IIdFactory.Contract.GetWallets(&_IIdFactory.CallOpts, _identity)
}

// GetWallets is a free data retrieval call binding the contract method 0x422c29a4.
//
// Solidity: function getWallets(address _identity) view returns(address[])
func (_IIdFactory *IIdFactoryCallerSession) GetWallets(_identity common.Address) ([]common.Address, error) {
	return _IIdFactory.Contract.GetWallets(&_IIdFactory.CallOpts, _identity)
}

// ImplementationAuthority is a free data retrieval call binding the contract method 0x2307f882.
//
// Solidity: function implementationAuthority() view returns(address)
func (_IIdFactory *IIdFactoryCaller) ImplementationAuthority(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IIdFactory.contract.Call(opts, &out, "implementationAuthority")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ImplementationAuthority is a free data retrieval call binding the contract method 0x2307f882.
//
// Solidity: function implementationAuthority() view returns(address)
func (_IIdFactory *IIdFactorySession) ImplementationAuthority() (common.Address, error) {
	return _IIdFactory.Contract.ImplementationAuthority(&_IIdFactory.CallOpts)
}

// ImplementationAuthority is a free data retrieval call binding the contract method 0x2307f882.
//
// Solidity: function implementationAuthority() view returns(address)
func (_IIdFactory *IIdFactoryCallerSession) ImplementationAuthority() (common.Address, error) {
	return _IIdFactory.Contract.ImplementationAuthority(&_IIdFactory.CallOpts)
}

// IsSaltTaken is a free data retrieval call binding the contract method 0x3a500451.
//
// Solidity: function isSaltTaken(string _salt) view returns(bool)
func (_IIdFactory *IIdFactoryCaller) IsSaltTaken(opts *bind.CallOpts, _salt string) (bool, error) {
	var out []interface{}
	err := _IIdFactory.contract.Call(opts, &out, "isSaltTaken", _salt)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSaltTaken is a free data retrieval call binding the contract method 0x3a500451.
//
// Solidity: function isSaltTaken(string _salt) view returns(bool)
func (_IIdFactory *IIdFactorySession) IsSaltTaken(_salt string) (bool, error) {
	return _IIdFactory.Contract.IsSaltTaken(&_IIdFactory.CallOpts, _salt)
}

// IsSaltTaken is a free data retrieval call binding the contract method 0x3a500451.
//
// Solidity: function isSaltTaken(string _salt) view returns(bool)
func (_IIdFactory *IIdFactoryCallerSession) IsSaltTaken(_salt string) (bool, error) {
	return _IIdFactory.Contract.IsSaltTaken(&_IIdFactory.CallOpts, _salt)
}

// IsTokenFactory is a free data retrieval call binding the contract method 0x3e3bc3d7.
//
// Solidity: function isTokenFactory(address _factory) view returns(bool)
func (_IIdFactory *IIdFactoryCaller) IsTokenFactory(opts *bind.CallOpts, _factory common.Address) (bool, error) {
	var out []interface{}
	err := _IIdFactory.contract.Call(opts, &out, "isTokenFactory", _factory)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenFactory is a free data retrieval call binding the contract method 0x3e3bc3d7.
//
// Solidity: function isTokenFactory(address _factory) view returns(bool)
func (_IIdFactory *IIdFactorySession) IsTokenFactory(_factory common.Address) (bool, error) {
	return _IIdFactory.Contract.IsTokenFactory(&_IIdFactory.CallOpts, _factory)
}

// IsTokenFactory is a free data retrieval call binding the contract method 0x3e3bc3d7.
//
// Solidity: function isTokenFactory(address _factory) view returns(bool)
func (_IIdFactory *IIdFactoryCallerSession) IsTokenFactory(_factory common.Address) (bool, error) {
	return _IIdFactory.Contract.IsTokenFactory(&_IIdFactory.CallOpts, _factory)
}

// AddTokenFactory is a paid mutator transaction binding the contract method 0x9ce19365.
//
// Solidity: function addTokenFactory(address _factory) returns()
func (_IIdFactory *IIdFactoryTransactor) AddTokenFactory(opts *bind.TransactOpts, _factory common.Address) (*types.Transaction, error) {
	return _IIdFactory.contract.Transact(opts, "addTokenFactory", _factory)
}

// AddTokenFactory is a paid mutator transaction binding the contract method 0x9ce19365.
//
// Solidity: function addTokenFactory(address _factory) returns()
func (_IIdFactory *IIdFactorySession) AddTokenFactory(_factory common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.AddTokenFactory(&_IIdFactory.TransactOpts, _factory)
}

// AddTokenFactory is a paid mutator transaction binding the contract method 0x9ce19365.
//
// Solidity: function addTokenFactory(address _factory) returns()
func (_IIdFactory *IIdFactoryTransactorSession) AddTokenFactory(_factory common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.AddTokenFactory(&_IIdFactory.TransactOpts, _factory)
}

// CreateIdentity is a paid mutator transaction binding the contract method 0x8e952bfe.
//
// Solidity: function createIdentity(address _wallet, string _salt) returns(address)
func (_IIdFactory *IIdFactoryTransactor) CreateIdentity(opts *bind.TransactOpts, _wallet common.Address, _salt string) (*types.Transaction, error) {
	return _IIdFactory.contract.Transact(opts, "createIdentity", _wallet, _salt)
}

// CreateIdentity is a paid mutator transaction binding the contract method 0x8e952bfe.
//
// Solidity: function createIdentity(address _wallet, string _salt) returns(address)
func (_IIdFactory *IIdFactorySession) CreateIdentity(_wallet common.Address, _salt string) (*types.Transaction, error) {
	return _IIdFactory.Contract.CreateIdentity(&_IIdFactory.TransactOpts, _wallet, _salt)
}

// CreateIdentity is a paid mutator transaction binding the contract method 0x8e952bfe.
//
// Solidity: function createIdentity(address _wallet, string _salt) returns(address)
func (_IIdFactory *IIdFactoryTransactorSession) CreateIdentity(_wallet common.Address, _salt string) (*types.Transaction, error) {
	return _IIdFactory.Contract.CreateIdentity(&_IIdFactory.TransactOpts, _wallet, _salt)
}

// CreateIdentityWithManagementKeys is a paid mutator transaction binding the contract method 0xfe5cd59a.
//
// Solidity: function createIdentityWithManagementKeys(address _wallet, string _salt, bytes32[] _managementKeys) returns(address)
func (_IIdFactory *IIdFactoryTransactor) CreateIdentityWithManagementKeys(opts *bind.TransactOpts, _wallet common.Address, _salt string, _managementKeys [][32]byte) (*types.Transaction, error) {
	return _IIdFactory.contract.Transact(opts, "createIdentityWithManagementKeys", _wallet, _salt, _managementKeys)
}

// CreateIdentityWithManagementKeys is a paid mutator transaction binding the contract method 0xfe5cd59a.
//
// Solidity: function createIdentityWithManagementKeys(address _wallet, string _salt, bytes32[] _managementKeys) returns(address)
func (_IIdFactory *IIdFactorySession) CreateIdentityWithManagementKeys(_wallet common.Address, _salt string, _managementKeys [][32]byte) (*types.Transaction, error) {
	return _IIdFactory.Contract.CreateIdentityWithManagementKeys(&_IIdFactory.TransactOpts, _wallet, _salt, _managementKeys)
}

// CreateIdentityWithManagementKeys is a paid mutator transaction binding the contract method 0xfe5cd59a.
//
// Solidity: function createIdentityWithManagementKeys(address _wallet, string _salt, bytes32[] _managementKeys) returns(address)
func (_IIdFactory *IIdFactoryTransactorSession) CreateIdentityWithManagementKeys(_wallet common.Address, _salt string, _managementKeys [][32]byte) (*types.Transaction, error) {
	return _IIdFactory.Contract.CreateIdentityWithManagementKeys(&_IIdFactory.TransactOpts, _wallet, _salt, _managementKeys)
}

// CreateTokenIdentity is a paid mutator transaction binding the contract method 0x3d56ff66.
//
// Solidity: function createTokenIdentity(address _token, address _tokenOwner, string _salt) returns(address)
func (_IIdFactory *IIdFactoryTransactor) CreateTokenIdentity(opts *bind.TransactOpts, _token common.Address, _tokenOwner common.Address, _salt string) (*types.Transaction, error) {
	return _IIdFactory.contract.Transact(opts, "createTokenIdentity", _token, _tokenOwner, _salt)
}

// CreateTokenIdentity is a paid mutator transaction binding the contract method 0x3d56ff66.
//
// Solidity: function createTokenIdentity(address _token, address _tokenOwner, string _salt) returns(address)
func (_IIdFactory *IIdFactorySession) CreateTokenIdentity(_token common.Address, _tokenOwner common.Address, _salt string) (*types.Transaction, error) {
	return _IIdFactory.Contract.CreateTokenIdentity(&_IIdFactory.TransactOpts, _token, _tokenOwner, _salt)
}

// CreateTokenIdentity is a paid mutator transaction binding the contract method 0x3d56ff66.
//
// Solidity: function createTokenIdentity(address _token, address _tokenOwner, string _salt) returns(address)
func (_IIdFactory *IIdFactoryTransactorSession) CreateTokenIdentity(_token common.Address, _tokenOwner common.Address, _salt string) (*types.Transaction, error) {
	return _IIdFactory.Contract.CreateTokenIdentity(&_IIdFactory.TransactOpts, _token, _tokenOwner, _salt)
}

// LinkWallet is a paid mutator transaction binding the contract method 0xb8bb8126.
//
// Solidity: function linkWallet(address _newWallet) returns()
func (_IIdFactory *IIdFactoryTransactor) LinkWallet(opts *bind.TransactOpts, _newWallet common.Address) (*types.Transaction, error) {
	return _IIdFactory.contract.Transact(opts, "linkWallet", _newWallet)
}

// LinkWallet is a paid mutator transaction binding the contract method 0xb8bb8126.
//
// Solidity: function linkWallet(address _newWallet) returns()
func (_IIdFactory *IIdFactorySession) LinkWallet(_newWallet common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.LinkWallet(&_IIdFactory.TransactOpts, _newWallet)
}

// LinkWallet is a paid mutator transaction binding the contract method 0xb8bb8126.
//
// Solidity: function linkWallet(address _newWallet) returns()
func (_IIdFactory *IIdFactoryTransactorSession) LinkWallet(_newWallet common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.LinkWallet(&_IIdFactory.TransactOpts, _newWallet)
}

// RemoveTokenFactory is a paid mutator transaction binding the contract method 0x937529ef.
//
// Solidity: function removeTokenFactory(address _factory) returns()
func (_IIdFactory *IIdFactoryTransactor) RemoveTokenFactory(opts *bind.TransactOpts, _factory common.Address) (*types.Transaction, error) {
	return _IIdFactory.contract.Transact(opts, "removeTokenFactory", _factory)
}

// RemoveTokenFactory is a paid mutator transaction binding the contract method 0x937529ef.
//
// Solidity: function removeTokenFactory(address _factory) returns()
func (_IIdFactory *IIdFactorySession) RemoveTokenFactory(_factory common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.RemoveTokenFactory(&_IIdFactory.TransactOpts, _factory)
}

// RemoveTokenFactory is a paid mutator transaction binding the contract method 0x937529ef.
//
// Solidity: function removeTokenFactory(address _factory) returns()
func (_IIdFactory *IIdFactoryTransactorSession) RemoveTokenFactory(_factory common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.RemoveTokenFactory(&_IIdFactory.TransactOpts, _factory)
}

// UnlinkWallet is a paid mutator transaction binding the contract method 0x5027dbe2.
//
// Solidity: function unlinkWallet(address _oldWallet) returns()
func (_IIdFactory *IIdFactoryTransactor) UnlinkWallet(opts *bind.TransactOpts, _oldWallet common.Address) (*types.Transaction, error) {
	return _IIdFactory.contract.Transact(opts, "unlinkWallet", _oldWallet)
}

// UnlinkWallet is a paid mutator transaction binding the contract method 0x5027dbe2.
//
// Solidity: function unlinkWallet(address _oldWallet) returns()
func (_IIdFactory *IIdFactorySession) UnlinkWallet(_oldWallet common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.UnlinkWallet(&_IIdFactory.TransactOpts, _oldWallet)
}

// UnlinkWallet is a paid mutator transaction binding the contract method 0x5027dbe2.
//
// Solidity: function unlinkWallet(address _oldWallet) returns()
func (_IIdFactory *IIdFactoryTransactorSession) UnlinkWallet(_oldWallet common.Address) (*types.Transaction, error) {
	return _IIdFactory.Contract.UnlinkWallet(&_IIdFactory.TransactOpts, _oldWallet)
}

// IIdFactoryDeployedIterator is returned from FilterDeployed and is used to iterate over the raw logs and unpacked data for Deployed events raised by the IIdFactory contract.
type IIdFactoryDeployedIterator struct {
	Event *IIdFactoryDeployed // Event containing the contract specifics and raw log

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
func (it *IIdFactoryDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdFactoryDeployed)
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
		it.Event = new(IIdFactoryDeployed)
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
func (it *IIdFactoryDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdFactoryDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdFactoryDeployed represents a Deployed event raised by the IIdFactory contract.
type IIdFactoryDeployed struct {
	Addr common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterDeployed is a free log retrieval operation binding the contract event 0xf40fcec21964ffb566044d083b4073f29f7f7929110ea19e1b3ebe375d89055e.
//
// Solidity: event Deployed(address indexed _addr)
func (_IIdFactory *IIdFactoryFilterer) FilterDeployed(opts *bind.FilterOpts, _addr []common.Address) (*IIdFactoryDeployedIterator, error) {

	var _addrRule []interface{}
	for _, _addrItem := range _addr {
		_addrRule = append(_addrRule, _addrItem)
	}

	logs, sub, err := _IIdFactory.contract.FilterLogs(opts, "Deployed", _addrRule)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryDeployedIterator{contract: _IIdFactory.contract, event: "Deployed", logs: logs, sub: sub}, nil
}

// WatchDeployed is a free log subscription operation binding the contract event 0xf40fcec21964ffb566044d083b4073f29f7f7929110ea19e1b3ebe375d89055e.
//
// Solidity: event Deployed(address indexed _addr)
func (_IIdFactory *IIdFactoryFilterer) WatchDeployed(opts *bind.WatchOpts, sink chan<- *IIdFactoryDeployed, _addr []common.Address) (event.Subscription, error) {

	var _addrRule []interface{}
	for _, _addrItem := range _addr {
		_addrRule = append(_addrRule, _addrItem)
	}

	logs, sub, err := _IIdFactory.contract.WatchLogs(opts, "Deployed", _addrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdFactoryDeployed)
				if err := _IIdFactory.contract.UnpackLog(event, "Deployed", log); err != nil {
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

// ParseDeployed is a log parse operation binding the contract event 0xf40fcec21964ffb566044d083b4073f29f7f7929110ea19e1b3ebe375d89055e.
//
// Solidity: event Deployed(address indexed _addr)
func (_IIdFactory *IIdFactoryFilterer) ParseDeployed(log types.Log) (*IIdFactoryDeployed, error) {
	event := new(IIdFactoryDeployed)
	if err := _IIdFactory.contract.UnpackLog(event, "Deployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdFactoryTokenFactoryAddedIterator is returned from FilterTokenFactoryAdded and is used to iterate over the raw logs and unpacked data for TokenFactoryAdded events raised by the IIdFactory contract.
type IIdFactoryTokenFactoryAddedIterator struct {
	Event *IIdFactoryTokenFactoryAdded // Event containing the contract specifics and raw log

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
func (it *IIdFactoryTokenFactoryAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdFactoryTokenFactoryAdded)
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
		it.Event = new(IIdFactoryTokenFactoryAdded)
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
func (it *IIdFactoryTokenFactoryAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdFactoryTokenFactoryAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdFactoryTokenFactoryAdded represents a TokenFactoryAdded event raised by the IIdFactory contract.
type IIdFactoryTokenFactoryAdded struct {
	Factory common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTokenFactoryAdded is a free log retrieval operation binding the contract event 0x45eb8ac5344d2d3f306550fe6e969ca4190526313c512afed851d052bf2ab2fd.
//
// Solidity: event TokenFactoryAdded(address indexed factory)
func (_IIdFactory *IIdFactoryFilterer) FilterTokenFactoryAdded(opts *bind.FilterOpts, factory []common.Address) (*IIdFactoryTokenFactoryAddedIterator, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _IIdFactory.contract.FilterLogs(opts, "TokenFactoryAdded", factoryRule)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryTokenFactoryAddedIterator{contract: _IIdFactory.contract, event: "TokenFactoryAdded", logs: logs, sub: sub}, nil
}

// WatchTokenFactoryAdded is a free log subscription operation binding the contract event 0x45eb8ac5344d2d3f306550fe6e969ca4190526313c512afed851d052bf2ab2fd.
//
// Solidity: event TokenFactoryAdded(address indexed factory)
func (_IIdFactory *IIdFactoryFilterer) WatchTokenFactoryAdded(opts *bind.WatchOpts, sink chan<- *IIdFactoryTokenFactoryAdded, factory []common.Address) (event.Subscription, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _IIdFactory.contract.WatchLogs(opts, "TokenFactoryAdded", factoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdFactoryTokenFactoryAdded)
				if err := _IIdFactory.contract.UnpackLog(event, "TokenFactoryAdded", log); err != nil {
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

// ParseTokenFactoryAdded is a log parse operation binding the contract event 0x45eb8ac5344d2d3f306550fe6e969ca4190526313c512afed851d052bf2ab2fd.
//
// Solidity: event TokenFactoryAdded(address indexed factory)
func (_IIdFactory *IIdFactoryFilterer) ParseTokenFactoryAdded(log types.Log) (*IIdFactoryTokenFactoryAdded, error) {
	event := new(IIdFactoryTokenFactoryAdded)
	if err := _IIdFactory.contract.UnpackLog(event, "TokenFactoryAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdFactoryTokenFactoryRemovedIterator is returned from FilterTokenFactoryRemoved and is used to iterate over the raw logs and unpacked data for TokenFactoryRemoved events raised by the IIdFactory contract.
type IIdFactoryTokenFactoryRemovedIterator struct {
	Event *IIdFactoryTokenFactoryRemoved // Event containing the contract specifics and raw log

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
func (it *IIdFactoryTokenFactoryRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdFactoryTokenFactoryRemoved)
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
		it.Event = new(IIdFactoryTokenFactoryRemoved)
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
func (it *IIdFactoryTokenFactoryRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdFactoryTokenFactoryRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdFactoryTokenFactoryRemoved represents a TokenFactoryRemoved event raised by the IIdFactory contract.
type IIdFactoryTokenFactoryRemoved struct {
	Factory common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTokenFactoryRemoved is a free log retrieval operation binding the contract event 0xd1fd5274f793d20291c0abfe42e1ef63213a11b34996d485f7afb8fe01424851.
//
// Solidity: event TokenFactoryRemoved(address indexed factory)
func (_IIdFactory *IIdFactoryFilterer) FilterTokenFactoryRemoved(opts *bind.FilterOpts, factory []common.Address) (*IIdFactoryTokenFactoryRemovedIterator, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _IIdFactory.contract.FilterLogs(opts, "TokenFactoryRemoved", factoryRule)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryTokenFactoryRemovedIterator{contract: _IIdFactory.contract, event: "TokenFactoryRemoved", logs: logs, sub: sub}, nil
}

// WatchTokenFactoryRemoved is a free log subscription operation binding the contract event 0xd1fd5274f793d20291c0abfe42e1ef63213a11b34996d485f7afb8fe01424851.
//
// Solidity: event TokenFactoryRemoved(address indexed factory)
func (_IIdFactory *IIdFactoryFilterer) WatchTokenFactoryRemoved(opts *bind.WatchOpts, sink chan<- *IIdFactoryTokenFactoryRemoved, factory []common.Address) (event.Subscription, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _IIdFactory.contract.WatchLogs(opts, "TokenFactoryRemoved", factoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdFactoryTokenFactoryRemoved)
				if err := _IIdFactory.contract.UnpackLog(event, "TokenFactoryRemoved", log); err != nil {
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

// ParseTokenFactoryRemoved is a log parse operation binding the contract event 0xd1fd5274f793d20291c0abfe42e1ef63213a11b34996d485f7afb8fe01424851.
//
// Solidity: event TokenFactoryRemoved(address indexed factory)
func (_IIdFactory *IIdFactoryFilterer) ParseTokenFactoryRemoved(log types.Log) (*IIdFactoryTokenFactoryRemoved, error) {
	event := new(IIdFactoryTokenFactoryRemoved)
	if err := _IIdFactory.contract.UnpackLog(event, "TokenFactoryRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdFactoryTokenLinkedIterator is returned from FilterTokenLinked and is used to iterate over the raw logs and unpacked data for TokenLinked events raised by the IIdFactory contract.
type IIdFactoryTokenLinkedIterator struct {
	Event *IIdFactoryTokenLinked // Event containing the contract specifics and raw log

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
func (it *IIdFactoryTokenLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdFactoryTokenLinked)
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
		it.Event = new(IIdFactoryTokenLinked)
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
func (it *IIdFactoryTokenLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdFactoryTokenLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdFactoryTokenLinked represents a TokenLinked event raised by the IIdFactory contract.
type IIdFactoryTokenLinked struct {
	Token    common.Address
	Identity common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTokenLinked is a free log retrieval operation binding the contract event 0xa8261d398ddc63db24cc53cd0c63c9464cabad1bc478ede2107b32c1c4010b7a.
//
// Solidity: event TokenLinked(address indexed token, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) FilterTokenLinked(opts *bind.FilterOpts, token []common.Address, identity []common.Address) (*IIdFactoryTokenLinkedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdFactory.contract.FilterLogs(opts, "TokenLinked", tokenRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryTokenLinkedIterator{contract: _IIdFactory.contract, event: "TokenLinked", logs: logs, sub: sub}, nil
}

// WatchTokenLinked is a free log subscription operation binding the contract event 0xa8261d398ddc63db24cc53cd0c63c9464cabad1bc478ede2107b32c1c4010b7a.
//
// Solidity: event TokenLinked(address indexed token, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) WatchTokenLinked(opts *bind.WatchOpts, sink chan<- *IIdFactoryTokenLinked, token []common.Address, identity []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdFactory.contract.WatchLogs(opts, "TokenLinked", tokenRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdFactoryTokenLinked)
				if err := _IIdFactory.contract.UnpackLog(event, "TokenLinked", log); err != nil {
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

// ParseTokenLinked is a log parse operation binding the contract event 0xa8261d398ddc63db24cc53cd0c63c9464cabad1bc478ede2107b32c1c4010b7a.
//
// Solidity: event TokenLinked(address indexed token, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) ParseTokenLinked(log types.Log) (*IIdFactoryTokenLinked, error) {
	event := new(IIdFactoryTokenLinked)
	if err := _IIdFactory.contract.UnpackLog(event, "TokenLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdFactoryWalletLinkedIterator is returned from FilterWalletLinked and is used to iterate over the raw logs and unpacked data for WalletLinked events raised by the IIdFactory contract.
type IIdFactoryWalletLinkedIterator struct {
	Event *IIdFactoryWalletLinked // Event containing the contract specifics and raw log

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
func (it *IIdFactoryWalletLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdFactoryWalletLinked)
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
		it.Event = new(IIdFactoryWalletLinked)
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
func (it *IIdFactoryWalletLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdFactoryWalletLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdFactoryWalletLinked represents a WalletLinked event raised by the IIdFactory contract.
type IIdFactoryWalletLinked struct {
	Wallet   common.Address
	Identity common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWalletLinked is a free log retrieval operation binding the contract event 0x8e0c709111388f5480579514d86663489ab1f206fe6da1a0c4d03ac8c318b3c6.
//
// Solidity: event WalletLinked(address indexed wallet, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) FilterWalletLinked(opts *bind.FilterOpts, wallet []common.Address, identity []common.Address) (*IIdFactoryWalletLinkedIterator, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdFactory.contract.FilterLogs(opts, "WalletLinked", walletRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryWalletLinkedIterator{contract: _IIdFactory.contract, event: "WalletLinked", logs: logs, sub: sub}, nil
}

// WatchWalletLinked is a free log subscription operation binding the contract event 0x8e0c709111388f5480579514d86663489ab1f206fe6da1a0c4d03ac8c318b3c6.
//
// Solidity: event WalletLinked(address indexed wallet, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) WatchWalletLinked(opts *bind.WatchOpts, sink chan<- *IIdFactoryWalletLinked, wallet []common.Address, identity []common.Address) (event.Subscription, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdFactory.contract.WatchLogs(opts, "WalletLinked", walletRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdFactoryWalletLinked)
				if err := _IIdFactory.contract.UnpackLog(event, "WalletLinked", log); err != nil {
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

// ParseWalletLinked is a log parse operation binding the contract event 0x8e0c709111388f5480579514d86663489ab1f206fe6da1a0c4d03ac8c318b3c6.
//
// Solidity: event WalletLinked(address indexed wallet, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) ParseWalletLinked(log types.Log) (*IIdFactoryWalletLinked, error) {
	event := new(IIdFactoryWalletLinked)
	if err := _IIdFactory.contract.UnpackLog(event, "WalletLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdFactoryWalletUnlinkedIterator is returned from FilterWalletUnlinked and is used to iterate over the raw logs and unpacked data for WalletUnlinked events raised by the IIdFactory contract.
type IIdFactoryWalletUnlinkedIterator struct {
	Event *IIdFactoryWalletUnlinked // Event containing the contract specifics and raw log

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
func (it *IIdFactoryWalletUnlinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdFactoryWalletUnlinked)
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
		it.Event = new(IIdFactoryWalletUnlinked)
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
func (it *IIdFactoryWalletUnlinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdFactoryWalletUnlinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdFactoryWalletUnlinked represents a WalletUnlinked event raised by the IIdFactory contract.
type IIdFactoryWalletUnlinked struct {
	Wallet   common.Address
	Identity common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWalletUnlinked is a free log retrieval operation binding the contract event 0x35e6fc363a4bf723d53b26c1a751674aca9c3ead425f0591f84f5540ede86f12.
//
// Solidity: event WalletUnlinked(address indexed wallet, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) FilterWalletUnlinked(opts *bind.FilterOpts, wallet []common.Address, identity []common.Address) (*IIdFactoryWalletUnlinkedIterator, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdFactory.contract.FilterLogs(opts, "WalletUnlinked", walletRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &IIdFactoryWalletUnlinkedIterator{contract: _IIdFactory.contract, event: "WalletUnlinked", logs: logs, sub: sub}, nil
}

// WatchWalletUnlinked is a free log subscription operation binding the contract event 0x35e6fc363a4bf723d53b26c1a751674aca9c3ead425f0591f84f5540ede86f12.
//
// Solidity: event WalletUnlinked(address indexed wallet, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) WatchWalletUnlinked(opts *bind.WatchOpts, sink chan<- *IIdFactoryWalletUnlinked, wallet []common.Address, identity []common.Address) (event.Subscription, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdFactory.contract.WatchLogs(opts, "WalletUnlinked", walletRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdFactoryWalletUnlinked)
				if err := _IIdFactory.contract.UnpackLog(event, "WalletUnlinked", log); err != nil {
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

// ParseWalletUnlinked is a log parse operation binding the contract event 0x35e6fc363a4bf723d53b26c1a751674aca9c3ead425f0591f84f5540ede86f12.
//
// Solidity: event WalletUnlinked(address indexed wallet, address indexed identity)
func (_IIdFactory *IIdFactoryFilterer) ParseWalletUnlinked(log types.Log) (*IIdFactoryWalletUnlinked, error) {
	event := new(IIdFactoryWalletUnlinked)
	if err := _IIdFactory.contract.UnpackLog(event, "WalletUnlinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
