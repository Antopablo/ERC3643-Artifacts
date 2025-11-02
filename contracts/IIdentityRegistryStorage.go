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

// IIdentityRegistryStorageMetaData contains all meta data concerning the IIdentityRegistryStorage contract.
var IIdentityRegistryStorageMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"investorAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint16\",\"name\":\"country\",\"type\":\"uint16\"}],\"name\":\"CountryModified\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"oldIdentity\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"newIdentity\",\"type\":\"address\"}],\"name\":\"IdentityModified\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"identityRegistry\",\"type\":\"address\"}],\"name\":\"IdentityRegistryBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"identityRegistry\",\"type\":\"address\"}],\"name\":\"IdentityRegistryUnbound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"investorAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"identity\",\"type\":\"address\"}],\"name\":\"IdentityStored\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"investorAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIIdentity\",\"name\":\"identity\",\"type\":\"address\"}],\"name\":\"IdentityUnstored\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"contractIIdentity\",\"name\":\"_identity\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"_country\",\"type\":\"uint16\"}],\"name\":\"addIdentityToStorage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_identityRegistry\",\"type\":\"address\"}],\"name\":\"bindIdentityRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"linkedIdentityRegistries\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"contractIIdentity\",\"name\":\"_identity\",\"type\":\"address\"}],\"name\":\"modifyStoredIdentity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"_country\",\"type\":\"uint16\"}],\"name\":\"modifyStoredInvestorCountry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"removeIdentityFromStorage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"storedIdentity\",\"outputs\":[{\"internalType\":\"contractIIdentity\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"storedInvestorCountry\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_identityRegistry\",\"type\":\"address\"}],\"name\":\"unbindIdentityRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IIdentityRegistryStorageABI is the input ABI used to generate the binding from.
// Deprecated: Use IIdentityRegistryStorageMetaData.ABI instead.
var IIdentityRegistryStorageABI = IIdentityRegistryStorageMetaData.ABI

// IIdentityRegistryStorage is an auto generated Go binding around an Ethereum contract.
type IIdentityRegistryStorage struct {
	IIdentityRegistryStorageCaller     // Read-only binding to the contract
	IIdentityRegistryStorageTransactor // Write-only binding to the contract
	IIdentityRegistryStorageFilterer   // Log filterer for contract events
}

// IIdentityRegistryStorageCaller is an auto generated read-only Go binding around an Ethereum contract.
type IIdentityRegistryStorageCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdentityRegistryStorageTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IIdentityRegistryStorageTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdentityRegistryStorageFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IIdentityRegistryStorageFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IIdentityRegistryStorageSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IIdentityRegistryStorageSession struct {
	Contract     *IIdentityRegistryStorage // Generic contract binding to set the session for
	CallOpts     bind.CallOpts             // Call options to use throughout this session
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// IIdentityRegistryStorageCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IIdentityRegistryStorageCallerSession struct {
	Contract *IIdentityRegistryStorageCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                   // Call options to use throughout this session
}

// IIdentityRegistryStorageTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IIdentityRegistryStorageTransactorSession struct {
	Contract     *IIdentityRegistryStorageTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                   // Transaction auth options to use throughout this session
}

// IIdentityRegistryStorageRaw is an auto generated low-level Go binding around an Ethereum contract.
type IIdentityRegistryStorageRaw struct {
	Contract *IIdentityRegistryStorage // Generic contract binding to access the raw methods on
}

// IIdentityRegistryStorageCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IIdentityRegistryStorageCallerRaw struct {
	Contract *IIdentityRegistryStorageCaller // Generic read-only contract binding to access the raw methods on
}

// IIdentityRegistryStorageTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IIdentityRegistryStorageTransactorRaw struct {
	Contract *IIdentityRegistryStorageTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIIdentityRegistryStorage creates a new instance of IIdentityRegistryStorage, bound to a specific deployed contract.
func NewIIdentityRegistryStorage(address common.Address, backend bind.ContractBackend) (*IIdentityRegistryStorage, error) {
	contract, err := bindIIdentityRegistryStorage(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorage{IIdentityRegistryStorageCaller: IIdentityRegistryStorageCaller{contract: contract}, IIdentityRegistryStorageTransactor: IIdentityRegistryStorageTransactor{contract: contract}, IIdentityRegistryStorageFilterer: IIdentityRegistryStorageFilterer{contract: contract}}, nil
}

// NewIIdentityRegistryStorageCaller creates a new read-only instance of IIdentityRegistryStorage, bound to a specific deployed contract.
func NewIIdentityRegistryStorageCaller(address common.Address, caller bind.ContractCaller) (*IIdentityRegistryStorageCaller, error) {
	contract, err := bindIIdentityRegistryStorage(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageCaller{contract: contract}, nil
}

// NewIIdentityRegistryStorageTransactor creates a new write-only instance of IIdentityRegistryStorage, bound to a specific deployed contract.
func NewIIdentityRegistryStorageTransactor(address common.Address, transactor bind.ContractTransactor) (*IIdentityRegistryStorageTransactor, error) {
	contract, err := bindIIdentityRegistryStorage(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageTransactor{contract: contract}, nil
}

// NewIIdentityRegistryStorageFilterer creates a new log filterer instance of IIdentityRegistryStorage, bound to a specific deployed contract.
func NewIIdentityRegistryStorageFilterer(address common.Address, filterer bind.ContractFilterer) (*IIdentityRegistryStorageFilterer, error) {
	contract, err := bindIIdentityRegistryStorage(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageFilterer{contract: contract}, nil
}

// bindIIdentityRegistryStorage binds a generic wrapper to an already deployed contract.
func bindIIdentityRegistryStorage(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IIdentityRegistryStorageMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIdentityRegistryStorage *IIdentityRegistryStorageRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIdentityRegistryStorage.Contract.IIdentityRegistryStorageCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIdentityRegistryStorage *IIdentityRegistryStorageRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.IIdentityRegistryStorageTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIdentityRegistryStorage *IIdentityRegistryStorageRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.IIdentityRegistryStorageTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IIdentityRegistryStorage *IIdentityRegistryStorageCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IIdentityRegistryStorage.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.contract.Transact(opts, method, params...)
}

// LinkedIdentityRegistries is a free data retrieval call binding the contract method 0xbf9eb959.
//
// Solidity: function linkedIdentityRegistries() view returns(address[])
func (_IIdentityRegistryStorage *IIdentityRegistryStorageCaller) LinkedIdentityRegistries(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _IIdentityRegistryStorage.contract.Call(opts, &out, "linkedIdentityRegistries")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// LinkedIdentityRegistries is a free data retrieval call binding the contract method 0xbf9eb959.
//
// Solidity: function linkedIdentityRegistries() view returns(address[])
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) LinkedIdentityRegistries() ([]common.Address, error) {
	return _IIdentityRegistryStorage.Contract.LinkedIdentityRegistries(&_IIdentityRegistryStorage.CallOpts)
}

// LinkedIdentityRegistries is a free data retrieval call binding the contract method 0xbf9eb959.
//
// Solidity: function linkedIdentityRegistries() view returns(address[])
func (_IIdentityRegistryStorage *IIdentityRegistryStorageCallerSession) LinkedIdentityRegistries() ([]common.Address, error) {
	return _IIdentityRegistryStorage.Contract.LinkedIdentityRegistries(&_IIdentityRegistryStorage.CallOpts)
}

// StoredIdentity is a free data retrieval call binding the contract method 0x7988d3a5.
//
// Solidity: function storedIdentity(address _userAddress) view returns(address)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageCaller) StoredIdentity(opts *bind.CallOpts, _userAddress common.Address) (common.Address, error) {
	var out []interface{}
	err := _IIdentityRegistryStorage.contract.Call(opts, &out, "storedIdentity", _userAddress)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StoredIdentity is a free data retrieval call binding the contract method 0x7988d3a5.
//
// Solidity: function storedIdentity(address _userAddress) view returns(address)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) StoredIdentity(_userAddress common.Address) (common.Address, error) {
	return _IIdentityRegistryStorage.Contract.StoredIdentity(&_IIdentityRegistryStorage.CallOpts, _userAddress)
}

// StoredIdentity is a free data retrieval call binding the contract method 0x7988d3a5.
//
// Solidity: function storedIdentity(address _userAddress) view returns(address)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageCallerSession) StoredIdentity(_userAddress common.Address) (common.Address, error) {
	return _IIdentityRegistryStorage.Contract.StoredIdentity(&_IIdentityRegistryStorage.CallOpts, _userAddress)
}

// StoredInvestorCountry is a free data retrieval call binding the contract method 0x727e13bc.
//
// Solidity: function storedInvestorCountry(address _userAddress) view returns(uint16)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageCaller) StoredInvestorCountry(opts *bind.CallOpts, _userAddress common.Address) (uint16, error) {
	var out []interface{}
	err := _IIdentityRegistryStorage.contract.Call(opts, &out, "storedInvestorCountry", _userAddress)

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// StoredInvestorCountry is a free data retrieval call binding the contract method 0x727e13bc.
//
// Solidity: function storedInvestorCountry(address _userAddress) view returns(uint16)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) StoredInvestorCountry(_userAddress common.Address) (uint16, error) {
	return _IIdentityRegistryStorage.Contract.StoredInvestorCountry(&_IIdentityRegistryStorage.CallOpts, _userAddress)
}

// StoredInvestorCountry is a free data retrieval call binding the contract method 0x727e13bc.
//
// Solidity: function storedInvestorCountry(address _userAddress) view returns(uint16)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageCallerSession) StoredInvestorCountry(_userAddress common.Address) (uint16, error) {
	return _IIdentityRegistryStorage.Contract.StoredInvestorCountry(&_IIdentityRegistryStorage.CallOpts, _userAddress)
}

// AddIdentityToStorage is a paid mutator transaction binding the contract method 0xa53410dd.
//
// Solidity: function addIdentityToStorage(address _userAddress, address _identity, uint16 _country) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactor) AddIdentityToStorage(opts *bind.TransactOpts, _userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.contract.Transact(opts, "addIdentityToStorage", _userAddress, _identity, _country)
}

// AddIdentityToStorage is a paid mutator transaction binding the contract method 0xa53410dd.
//
// Solidity: function addIdentityToStorage(address _userAddress, address _identity, uint16 _country) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) AddIdentityToStorage(_userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.AddIdentityToStorage(&_IIdentityRegistryStorage.TransactOpts, _userAddress, _identity, _country)
}

// AddIdentityToStorage is a paid mutator transaction binding the contract method 0xa53410dd.
//
// Solidity: function addIdentityToStorage(address _userAddress, address _identity, uint16 _country) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorSession) AddIdentityToStorage(_userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.AddIdentityToStorage(&_IIdentityRegistryStorage.TransactOpts, _userAddress, _identity, _country)
}

// BindIdentityRegistry is a paid mutator transaction binding the contract method 0x690a49f9.
//
// Solidity: function bindIdentityRegistry(address _identityRegistry) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactor) BindIdentityRegistry(opts *bind.TransactOpts, _identityRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.contract.Transact(opts, "bindIdentityRegistry", _identityRegistry)
}

// BindIdentityRegistry is a paid mutator transaction binding the contract method 0x690a49f9.
//
// Solidity: function bindIdentityRegistry(address _identityRegistry) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) BindIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.BindIdentityRegistry(&_IIdentityRegistryStorage.TransactOpts, _identityRegistry)
}

// BindIdentityRegistry is a paid mutator transaction binding the contract method 0x690a49f9.
//
// Solidity: function bindIdentityRegistry(address _identityRegistry) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorSession) BindIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.BindIdentityRegistry(&_IIdentityRegistryStorage.TransactOpts, _identityRegistry)
}

// ModifyStoredIdentity is a paid mutator transaction binding the contract method 0xe805cf86.
//
// Solidity: function modifyStoredIdentity(address _userAddress, address _identity) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactor) ModifyStoredIdentity(opts *bind.TransactOpts, _userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.contract.Transact(opts, "modifyStoredIdentity", _userAddress, _identity)
}

// ModifyStoredIdentity is a paid mutator transaction binding the contract method 0xe805cf86.
//
// Solidity: function modifyStoredIdentity(address _userAddress, address _identity) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) ModifyStoredIdentity(_userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.ModifyStoredIdentity(&_IIdentityRegistryStorage.TransactOpts, _userAddress, _identity)
}

// ModifyStoredIdentity is a paid mutator transaction binding the contract method 0xe805cf86.
//
// Solidity: function modifyStoredIdentity(address _userAddress, address _identity) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorSession) ModifyStoredIdentity(_userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.ModifyStoredIdentity(&_IIdentityRegistryStorage.TransactOpts, _userAddress, _identity)
}

// ModifyStoredInvestorCountry is a paid mutator transaction binding the contract method 0x9f3418d5.
//
// Solidity: function modifyStoredInvestorCountry(address _userAddress, uint16 _country) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactor) ModifyStoredInvestorCountry(opts *bind.TransactOpts, _userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.contract.Transact(opts, "modifyStoredInvestorCountry", _userAddress, _country)
}

// ModifyStoredInvestorCountry is a paid mutator transaction binding the contract method 0x9f3418d5.
//
// Solidity: function modifyStoredInvestorCountry(address _userAddress, uint16 _country) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) ModifyStoredInvestorCountry(_userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.ModifyStoredInvestorCountry(&_IIdentityRegistryStorage.TransactOpts, _userAddress, _country)
}

// ModifyStoredInvestorCountry is a paid mutator transaction binding the contract method 0x9f3418d5.
//
// Solidity: function modifyStoredInvestorCountry(address _userAddress, uint16 _country) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorSession) ModifyStoredInvestorCountry(_userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.ModifyStoredInvestorCountry(&_IIdentityRegistryStorage.TransactOpts, _userAddress, _country)
}

// RemoveIdentityFromStorage is a paid mutator transaction binding the contract method 0xcf191bcd.
//
// Solidity: function removeIdentityFromStorage(address _userAddress) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactor) RemoveIdentityFromStorage(opts *bind.TransactOpts, _userAddress common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.contract.Transact(opts, "removeIdentityFromStorage", _userAddress)
}

// RemoveIdentityFromStorage is a paid mutator transaction binding the contract method 0xcf191bcd.
//
// Solidity: function removeIdentityFromStorage(address _userAddress) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) RemoveIdentityFromStorage(_userAddress common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.RemoveIdentityFromStorage(&_IIdentityRegistryStorage.TransactOpts, _userAddress)
}

// RemoveIdentityFromStorage is a paid mutator transaction binding the contract method 0xcf191bcd.
//
// Solidity: function removeIdentityFromStorage(address _userAddress) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorSession) RemoveIdentityFromStorage(_userAddress common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.RemoveIdentityFromStorage(&_IIdentityRegistryStorage.TransactOpts, _userAddress)
}

// UnbindIdentityRegistry is a paid mutator transaction binding the contract method 0x97a012f7.
//
// Solidity: function unbindIdentityRegistry(address _identityRegistry) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactor) UnbindIdentityRegistry(opts *bind.TransactOpts, _identityRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.contract.Transact(opts, "unbindIdentityRegistry", _identityRegistry)
}

// UnbindIdentityRegistry is a paid mutator transaction binding the contract method 0x97a012f7.
//
// Solidity: function unbindIdentityRegistry(address _identityRegistry) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageSession) UnbindIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.UnbindIdentityRegistry(&_IIdentityRegistryStorage.TransactOpts, _identityRegistry)
}

// UnbindIdentityRegistry is a paid mutator transaction binding the contract method 0x97a012f7.
//
// Solidity: function unbindIdentityRegistry(address _identityRegistry) returns()
func (_IIdentityRegistryStorage *IIdentityRegistryStorageTransactorSession) UnbindIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _IIdentityRegistryStorage.Contract.UnbindIdentityRegistry(&_IIdentityRegistryStorage.TransactOpts, _identityRegistry)
}

// IIdentityRegistryStorageCountryModifiedIterator is returned from FilterCountryModified and is used to iterate over the raw logs and unpacked data for CountryModified events raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageCountryModifiedIterator struct {
	Event *IIdentityRegistryStorageCountryModified // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryStorageCountryModifiedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryStorageCountryModified)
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
		it.Event = new(IIdentityRegistryStorageCountryModified)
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
func (it *IIdentityRegistryStorageCountryModifiedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryStorageCountryModifiedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryStorageCountryModified represents a CountryModified event raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageCountryModified struct {
	InvestorAddress common.Address
	Country         uint16
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterCountryModified is a free log retrieval operation binding the contract event 0x20965fcdc6eed7ae398065b40ece4e732ba667992ca819fc54e80e9f2047c4cf.
//
// Solidity: event CountryModified(address indexed investorAddress, uint16 indexed country)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) FilterCountryModified(opts *bind.FilterOpts, investorAddress []common.Address, country []uint16) (*IIdentityRegistryStorageCountryModifiedIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var countryRule []interface{}
	for _, countryItem := range country {
		countryRule = append(countryRule, countryItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.FilterLogs(opts, "CountryModified", investorAddressRule, countryRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageCountryModifiedIterator{contract: _IIdentityRegistryStorage.contract, event: "CountryModified", logs: logs, sub: sub}, nil
}

// WatchCountryModified is a free log subscription operation binding the contract event 0x20965fcdc6eed7ae398065b40ece4e732ba667992ca819fc54e80e9f2047c4cf.
//
// Solidity: event CountryModified(address indexed investorAddress, uint16 indexed country)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) WatchCountryModified(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryStorageCountryModified, investorAddress []common.Address, country []uint16) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var countryRule []interface{}
	for _, countryItem := range country {
		countryRule = append(countryRule, countryItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.WatchLogs(opts, "CountryModified", investorAddressRule, countryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryStorageCountryModified)
				if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "CountryModified", log); err != nil {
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

// ParseCountryModified is a log parse operation binding the contract event 0x20965fcdc6eed7ae398065b40ece4e732ba667992ca819fc54e80e9f2047c4cf.
//
// Solidity: event CountryModified(address indexed investorAddress, uint16 indexed country)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) ParseCountryModified(log types.Log) (*IIdentityRegistryStorageCountryModified, error) {
	event := new(IIdentityRegistryStorageCountryModified)
	if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "CountryModified", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryStorageIdentityModifiedIterator is returned from FilterIdentityModified and is used to iterate over the raw logs and unpacked data for IdentityModified events raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityModifiedIterator struct {
	Event *IIdentityRegistryStorageIdentityModified // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryStorageIdentityModifiedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryStorageIdentityModified)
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
		it.Event = new(IIdentityRegistryStorageIdentityModified)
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
func (it *IIdentityRegistryStorageIdentityModifiedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryStorageIdentityModifiedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryStorageIdentityModified represents a IdentityModified event raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityModified struct {
	OldIdentity common.Address
	NewIdentity common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterIdentityModified is a free log retrieval operation binding the contract event 0x556ce885dfcea52155c773f1ed2e58781c51945c13030ab8f793c61f51d1b808.
//
// Solidity: event IdentityModified(address indexed oldIdentity, address indexed newIdentity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) FilterIdentityModified(opts *bind.FilterOpts, oldIdentity []common.Address, newIdentity []common.Address) (*IIdentityRegistryStorageIdentityModifiedIterator, error) {

	var oldIdentityRule []interface{}
	for _, oldIdentityItem := range oldIdentity {
		oldIdentityRule = append(oldIdentityRule, oldIdentityItem)
	}
	var newIdentityRule []interface{}
	for _, newIdentityItem := range newIdentity {
		newIdentityRule = append(newIdentityRule, newIdentityItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.FilterLogs(opts, "IdentityModified", oldIdentityRule, newIdentityRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageIdentityModifiedIterator{contract: _IIdentityRegistryStorage.contract, event: "IdentityModified", logs: logs, sub: sub}, nil
}

// WatchIdentityModified is a free log subscription operation binding the contract event 0x556ce885dfcea52155c773f1ed2e58781c51945c13030ab8f793c61f51d1b808.
//
// Solidity: event IdentityModified(address indexed oldIdentity, address indexed newIdentity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) WatchIdentityModified(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryStorageIdentityModified, oldIdentity []common.Address, newIdentity []common.Address) (event.Subscription, error) {

	var oldIdentityRule []interface{}
	for _, oldIdentityItem := range oldIdentity {
		oldIdentityRule = append(oldIdentityRule, oldIdentityItem)
	}
	var newIdentityRule []interface{}
	for _, newIdentityItem := range newIdentity {
		newIdentityRule = append(newIdentityRule, newIdentityItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.WatchLogs(opts, "IdentityModified", oldIdentityRule, newIdentityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryStorageIdentityModified)
				if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityModified", log); err != nil {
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

// ParseIdentityModified is a log parse operation binding the contract event 0x556ce885dfcea52155c773f1ed2e58781c51945c13030ab8f793c61f51d1b808.
//
// Solidity: event IdentityModified(address indexed oldIdentity, address indexed newIdentity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) ParseIdentityModified(log types.Log) (*IIdentityRegistryStorageIdentityModified, error) {
	event := new(IIdentityRegistryStorageIdentityModified)
	if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityModified", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryStorageIdentityRegistryBoundIterator is returned from FilterIdentityRegistryBound and is used to iterate over the raw logs and unpacked data for IdentityRegistryBound events raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityRegistryBoundIterator struct {
	Event *IIdentityRegistryStorageIdentityRegistryBound // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryStorageIdentityRegistryBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryStorageIdentityRegistryBound)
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
		it.Event = new(IIdentityRegistryStorageIdentityRegistryBound)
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
func (it *IIdentityRegistryStorageIdentityRegistryBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryStorageIdentityRegistryBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryStorageIdentityRegistryBound represents a IdentityRegistryBound event raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityRegistryBound struct {
	IdentityRegistry common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterIdentityRegistryBound is a free log retrieval operation binding the contract event 0x500c250171aa20e861b680f93502547b9d436eda7d4c537fc360db6e0c6eedfb.
//
// Solidity: event IdentityRegistryBound(address indexed identityRegistry)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) FilterIdentityRegistryBound(opts *bind.FilterOpts, identityRegistry []common.Address) (*IIdentityRegistryStorageIdentityRegistryBoundIterator, error) {

	var identityRegistryRule []interface{}
	for _, identityRegistryItem := range identityRegistry {
		identityRegistryRule = append(identityRegistryRule, identityRegistryItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.FilterLogs(opts, "IdentityRegistryBound", identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageIdentityRegistryBoundIterator{contract: _IIdentityRegistryStorage.contract, event: "IdentityRegistryBound", logs: logs, sub: sub}, nil
}

// WatchIdentityRegistryBound is a free log subscription operation binding the contract event 0x500c250171aa20e861b680f93502547b9d436eda7d4c537fc360db6e0c6eedfb.
//
// Solidity: event IdentityRegistryBound(address indexed identityRegistry)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) WatchIdentityRegistryBound(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryStorageIdentityRegistryBound, identityRegistry []common.Address) (event.Subscription, error) {

	var identityRegistryRule []interface{}
	for _, identityRegistryItem := range identityRegistry {
		identityRegistryRule = append(identityRegistryRule, identityRegistryItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.WatchLogs(opts, "IdentityRegistryBound", identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryStorageIdentityRegistryBound)
				if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityRegistryBound", log); err != nil {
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

// ParseIdentityRegistryBound is a log parse operation binding the contract event 0x500c250171aa20e861b680f93502547b9d436eda7d4c537fc360db6e0c6eedfb.
//
// Solidity: event IdentityRegistryBound(address indexed identityRegistry)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) ParseIdentityRegistryBound(log types.Log) (*IIdentityRegistryStorageIdentityRegistryBound, error) {
	event := new(IIdentityRegistryStorageIdentityRegistryBound)
	if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityRegistryBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryStorageIdentityRegistryUnboundIterator is returned from FilterIdentityRegistryUnbound and is used to iterate over the raw logs and unpacked data for IdentityRegistryUnbound events raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityRegistryUnboundIterator struct {
	Event *IIdentityRegistryStorageIdentityRegistryUnbound // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryStorageIdentityRegistryUnboundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryStorageIdentityRegistryUnbound)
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
		it.Event = new(IIdentityRegistryStorageIdentityRegistryUnbound)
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
func (it *IIdentityRegistryStorageIdentityRegistryUnboundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryStorageIdentityRegistryUnboundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryStorageIdentityRegistryUnbound represents a IdentityRegistryUnbound event raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityRegistryUnbound struct {
	IdentityRegistry common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterIdentityRegistryUnbound is a free log retrieval operation binding the contract event 0x51f353eb5801583fdf2706e43c045b62fdf6b1566820b349390616363ecf72c9.
//
// Solidity: event IdentityRegistryUnbound(address indexed identityRegistry)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) FilterIdentityRegistryUnbound(opts *bind.FilterOpts, identityRegistry []common.Address) (*IIdentityRegistryStorageIdentityRegistryUnboundIterator, error) {

	var identityRegistryRule []interface{}
	for _, identityRegistryItem := range identityRegistry {
		identityRegistryRule = append(identityRegistryRule, identityRegistryItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.FilterLogs(opts, "IdentityRegistryUnbound", identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageIdentityRegistryUnboundIterator{contract: _IIdentityRegistryStorage.contract, event: "IdentityRegistryUnbound", logs: logs, sub: sub}, nil
}

// WatchIdentityRegistryUnbound is a free log subscription operation binding the contract event 0x51f353eb5801583fdf2706e43c045b62fdf6b1566820b349390616363ecf72c9.
//
// Solidity: event IdentityRegistryUnbound(address indexed identityRegistry)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) WatchIdentityRegistryUnbound(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryStorageIdentityRegistryUnbound, identityRegistry []common.Address) (event.Subscription, error) {

	var identityRegistryRule []interface{}
	for _, identityRegistryItem := range identityRegistry {
		identityRegistryRule = append(identityRegistryRule, identityRegistryItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.WatchLogs(opts, "IdentityRegistryUnbound", identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryStorageIdentityRegistryUnbound)
				if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityRegistryUnbound", log); err != nil {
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

// ParseIdentityRegistryUnbound is a log parse operation binding the contract event 0x51f353eb5801583fdf2706e43c045b62fdf6b1566820b349390616363ecf72c9.
//
// Solidity: event IdentityRegistryUnbound(address indexed identityRegistry)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) ParseIdentityRegistryUnbound(log types.Log) (*IIdentityRegistryStorageIdentityRegistryUnbound, error) {
	event := new(IIdentityRegistryStorageIdentityRegistryUnbound)
	if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityRegistryUnbound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryStorageIdentityStoredIterator is returned from FilterIdentityStored and is used to iterate over the raw logs and unpacked data for IdentityStored events raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityStoredIterator struct {
	Event *IIdentityRegistryStorageIdentityStored // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryStorageIdentityStoredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryStorageIdentityStored)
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
		it.Event = new(IIdentityRegistryStorageIdentityStored)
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
func (it *IIdentityRegistryStorageIdentityStoredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryStorageIdentityStoredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryStorageIdentityStored represents a IdentityStored event raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityStored struct {
	InvestorAddress common.Address
	Identity        common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityStored is a free log retrieval operation binding the contract event 0x0030dea7e9c9afaa2e3c9810f2fc9b5181f1bad74ca5a8db85f746a33585e747.
//
// Solidity: event IdentityStored(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) FilterIdentityStored(opts *bind.FilterOpts, investorAddress []common.Address, identity []common.Address) (*IIdentityRegistryStorageIdentityStoredIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.FilterLogs(opts, "IdentityStored", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageIdentityStoredIterator{contract: _IIdentityRegistryStorage.contract, event: "IdentityStored", logs: logs, sub: sub}, nil
}

// WatchIdentityStored is a free log subscription operation binding the contract event 0x0030dea7e9c9afaa2e3c9810f2fc9b5181f1bad74ca5a8db85f746a33585e747.
//
// Solidity: event IdentityStored(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) WatchIdentityStored(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryStorageIdentityStored, investorAddress []common.Address, identity []common.Address) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.WatchLogs(opts, "IdentityStored", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryStorageIdentityStored)
				if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityStored", log); err != nil {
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

// ParseIdentityStored is a log parse operation binding the contract event 0x0030dea7e9c9afaa2e3c9810f2fc9b5181f1bad74ca5a8db85f746a33585e747.
//
// Solidity: event IdentityStored(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) ParseIdentityStored(log types.Log) (*IIdentityRegistryStorageIdentityStored, error) {
	event := new(IIdentityRegistryStorageIdentityStored)
	if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityStored", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IIdentityRegistryStorageIdentityUnstoredIterator is returned from FilterIdentityUnstored and is used to iterate over the raw logs and unpacked data for IdentityUnstored events raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityUnstoredIterator struct {
	Event *IIdentityRegistryStorageIdentityUnstored // Event containing the contract specifics and raw log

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
func (it *IIdentityRegistryStorageIdentityUnstoredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IIdentityRegistryStorageIdentityUnstored)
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
		it.Event = new(IIdentityRegistryStorageIdentityUnstored)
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
func (it *IIdentityRegistryStorageIdentityUnstoredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IIdentityRegistryStorageIdentityUnstoredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IIdentityRegistryStorageIdentityUnstored represents a IdentityUnstored event raised by the IIdentityRegistryStorage contract.
type IIdentityRegistryStorageIdentityUnstored struct {
	InvestorAddress common.Address
	Identity        common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityUnstored is a free log retrieval operation binding the contract event 0xca6a4c3370b859312246e7f086284076e557997e10d856b716c23ab67067790b.
//
// Solidity: event IdentityUnstored(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) FilterIdentityUnstored(opts *bind.FilterOpts, investorAddress []common.Address, identity []common.Address) (*IIdentityRegistryStorageIdentityUnstoredIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.FilterLogs(opts, "IdentityUnstored", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &IIdentityRegistryStorageIdentityUnstoredIterator{contract: _IIdentityRegistryStorage.contract, event: "IdentityUnstored", logs: logs, sub: sub}, nil
}

// WatchIdentityUnstored is a free log subscription operation binding the contract event 0xca6a4c3370b859312246e7f086284076e557997e10d856b716c23ab67067790b.
//
// Solidity: event IdentityUnstored(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) WatchIdentityUnstored(opts *bind.WatchOpts, sink chan<- *IIdentityRegistryStorageIdentityUnstored, investorAddress []common.Address, identity []common.Address) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _IIdentityRegistryStorage.contract.WatchLogs(opts, "IdentityUnstored", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IIdentityRegistryStorageIdentityUnstored)
				if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityUnstored", log); err != nil {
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

// ParseIdentityUnstored is a log parse operation binding the contract event 0xca6a4c3370b859312246e7f086284076e557997e10d856b716c23ab67067790b.
//
// Solidity: event IdentityUnstored(address indexed investorAddress, address indexed identity)
func (_IIdentityRegistryStorage *IIdentityRegistryStorageFilterer) ParseIdentityUnstored(log types.Log) (*IIdentityRegistryStorageIdentityUnstored, error) {
	event := new(IIdentityRegistryStorageIdentityUnstored)
	if err := _IIdentityRegistryStorage.contract.UnpackLog(event, "IdentityUnstored", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
