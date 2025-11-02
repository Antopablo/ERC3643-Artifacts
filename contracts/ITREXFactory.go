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

// ITREXFactoryClaimDetails is an auto generated low-level Go binding around an user-defined struct.
type ITREXFactoryClaimDetails struct {
	ClaimTopics  []*big.Int
	Issuers      []common.Address
	IssuerClaims [][]*big.Int
}

// ITREXFactoryTokenDetails is an auto generated low-level Go binding around an user-defined struct.
type ITREXFactoryTokenDetails struct {
	Owner              common.Address
	Name               string
	Symbol             string
	Decimals           uint8
	Irs                common.Address
	ONCHAINID          common.Address
	IrAgents           []common.Address
	TokenAgents        []common.Address
	ComplianceModules  []common.Address
	ComplianceSettings [][]byte
}

// ITREXFactoryMetaData contains all meta data concerning the ITREXFactory contract.
var ITREXFactoryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"}],\"name\":\"Deployed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_idFactory\",\"type\":\"address\"}],\"name\":\"IdFactorySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_implementationAuthority\",\"type\":\"address\"}],\"name\":\"ImplementationAuthoritySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_ir\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_irs\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_tir\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_ctr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_mc\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"string\",\"name\":\"_salt\",\"type\":\"string\"}],\"name\":\"TREXSuiteDeployed\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_salt\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"decimals\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"irs\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ONCHAINID\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"irAgents\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokenAgents\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"complianceModules\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"complianceSettings\",\"type\":\"bytes[]\"}],\"internalType\":\"structITREXFactory.TokenDetails\",\"name\":\"_tokenDetails\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256[]\",\"name\":\"claimTopics\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"issuers\",\"type\":\"address[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"issuerClaims\",\"type\":\"uint256[][]\"}],\"internalType\":\"structITREXFactory.ClaimDetails\",\"name\":\"_claimDetails\",\"type\":\"tuple\"}],\"name\":\"deployTREXSuite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getIdFactory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getImplementationAuthority\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_salt\",\"type\":\"string\"}],\"name\":\"getToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_contract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"recoverContractOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_idFactory\",\"type\":\"address\"}],\"name\":\"setIdFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_implementationAuthority\",\"type\":\"address\"}],\"name\":\"setImplementationAuthority\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ITREXFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use ITREXFactoryMetaData.ABI instead.
var ITREXFactoryABI = ITREXFactoryMetaData.ABI

// ITREXFactory is an auto generated Go binding around an Ethereum contract.
type ITREXFactory struct {
	ITREXFactoryCaller     // Read-only binding to the contract
	ITREXFactoryTransactor // Write-only binding to the contract
	ITREXFactoryFilterer   // Log filterer for contract events
}

// ITREXFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ITREXFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITREXFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ITREXFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITREXFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ITREXFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ITREXFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ITREXFactorySession struct {
	Contract     *ITREXFactory     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ITREXFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ITREXFactoryCallerSession struct {
	Contract *ITREXFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// ITREXFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ITREXFactoryTransactorSession struct {
	Contract     *ITREXFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// ITREXFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ITREXFactoryRaw struct {
	Contract *ITREXFactory // Generic contract binding to access the raw methods on
}

// ITREXFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ITREXFactoryCallerRaw struct {
	Contract *ITREXFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// ITREXFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ITREXFactoryTransactorRaw struct {
	Contract *ITREXFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewITREXFactory creates a new instance of ITREXFactory, bound to a specific deployed contract.
func NewITREXFactory(address common.Address, backend bind.ContractBackend) (*ITREXFactory, error) {
	contract, err := bindITREXFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ITREXFactory{ITREXFactoryCaller: ITREXFactoryCaller{contract: contract}, ITREXFactoryTransactor: ITREXFactoryTransactor{contract: contract}, ITREXFactoryFilterer: ITREXFactoryFilterer{contract: contract}}, nil
}

// NewITREXFactoryCaller creates a new read-only instance of ITREXFactory, bound to a specific deployed contract.
func NewITREXFactoryCaller(address common.Address, caller bind.ContractCaller) (*ITREXFactoryCaller, error) {
	contract, err := bindITREXFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ITREXFactoryCaller{contract: contract}, nil
}

// NewITREXFactoryTransactor creates a new write-only instance of ITREXFactory, bound to a specific deployed contract.
func NewITREXFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*ITREXFactoryTransactor, error) {
	contract, err := bindITREXFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ITREXFactoryTransactor{contract: contract}, nil
}

// NewITREXFactoryFilterer creates a new log filterer instance of ITREXFactory, bound to a specific deployed contract.
func NewITREXFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*ITREXFactoryFilterer, error) {
	contract, err := bindITREXFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ITREXFactoryFilterer{contract: contract}, nil
}

// bindITREXFactory binds a generic wrapper to an already deployed contract.
func bindITREXFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ITREXFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ITREXFactory *ITREXFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ITREXFactory.Contract.ITREXFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ITREXFactory *ITREXFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ITREXFactory.Contract.ITREXFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ITREXFactory *ITREXFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ITREXFactory.Contract.ITREXFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ITREXFactory *ITREXFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ITREXFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ITREXFactory *ITREXFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ITREXFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ITREXFactory *ITREXFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ITREXFactory.Contract.contract.Transact(opts, method, params...)
}

// GetIdFactory is a free data retrieval call binding the contract method 0x5f2773a5.
//
// Solidity: function getIdFactory() view returns(address)
func (_ITREXFactory *ITREXFactoryCaller) GetIdFactory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXFactory.contract.Call(opts, &out, "getIdFactory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetIdFactory is a free data retrieval call binding the contract method 0x5f2773a5.
//
// Solidity: function getIdFactory() view returns(address)
func (_ITREXFactory *ITREXFactorySession) GetIdFactory() (common.Address, error) {
	return _ITREXFactory.Contract.GetIdFactory(&_ITREXFactory.CallOpts)
}

// GetIdFactory is a free data retrieval call binding the contract method 0x5f2773a5.
//
// Solidity: function getIdFactory() view returns(address)
func (_ITREXFactory *ITREXFactoryCallerSession) GetIdFactory() (common.Address, error) {
	return _ITREXFactory.Contract.GetIdFactory(&_ITREXFactory.CallOpts)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_ITREXFactory *ITREXFactoryCaller) GetImplementationAuthority(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ITREXFactory.contract.Call(opts, &out, "getImplementationAuthority")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_ITREXFactory *ITREXFactorySession) GetImplementationAuthority() (common.Address, error) {
	return _ITREXFactory.Contract.GetImplementationAuthority(&_ITREXFactory.CallOpts)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_ITREXFactory *ITREXFactoryCallerSession) GetImplementationAuthority() (common.Address, error) {
	return _ITREXFactory.Contract.GetImplementationAuthority(&_ITREXFactory.CallOpts)
}

// GetToken is a free data retrieval call binding the contract method 0xc1733f68.
//
// Solidity: function getToken(string _salt) view returns(address)
func (_ITREXFactory *ITREXFactoryCaller) GetToken(opts *bind.CallOpts, _salt string) (common.Address, error) {
	var out []interface{}
	err := _ITREXFactory.contract.Call(opts, &out, "getToken", _salt)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetToken is a free data retrieval call binding the contract method 0xc1733f68.
//
// Solidity: function getToken(string _salt) view returns(address)
func (_ITREXFactory *ITREXFactorySession) GetToken(_salt string) (common.Address, error) {
	return _ITREXFactory.Contract.GetToken(&_ITREXFactory.CallOpts, _salt)
}

// GetToken is a free data retrieval call binding the contract method 0xc1733f68.
//
// Solidity: function getToken(string _salt) view returns(address)
func (_ITREXFactory *ITREXFactoryCallerSession) GetToken(_salt string) (common.Address, error) {
	return _ITREXFactory.Contract.GetToken(&_ITREXFactory.CallOpts, _salt)
}

// DeployTREXSuite is a paid mutator transaction binding the contract method 0xcf753d37.
//
// Solidity: function deployTREXSuite(string _salt, (address,string,string,uint8,address,address,address[],address[],address[],bytes[]) _tokenDetails, (uint256[],address[],uint256[][]) _claimDetails) returns()
func (_ITREXFactory *ITREXFactoryTransactor) DeployTREXSuite(opts *bind.TransactOpts, _salt string, _tokenDetails ITREXFactoryTokenDetails, _claimDetails ITREXFactoryClaimDetails) (*types.Transaction, error) {
	return _ITREXFactory.contract.Transact(opts, "deployTREXSuite", _salt, _tokenDetails, _claimDetails)
}

// DeployTREXSuite is a paid mutator transaction binding the contract method 0xcf753d37.
//
// Solidity: function deployTREXSuite(string _salt, (address,string,string,uint8,address,address,address[],address[],address[],bytes[]) _tokenDetails, (uint256[],address[],uint256[][]) _claimDetails) returns()
func (_ITREXFactory *ITREXFactorySession) DeployTREXSuite(_salt string, _tokenDetails ITREXFactoryTokenDetails, _claimDetails ITREXFactoryClaimDetails) (*types.Transaction, error) {
	return _ITREXFactory.Contract.DeployTREXSuite(&_ITREXFactory.TransactOpts, _salt, _tokenDetails, _claimDetails)
}

// DeployTREXSuite is a paid mutator transaction binding the contract method 0xcf753d37.
//
// Solidity: function deployTREXSuite(string _salt, (address,string,string,uint8,address,address,address[],address[],address[],bytes[]) _tokenDetails, (uint256[],address[],uint256[][]) _claimDetails) returns()
func (_ITREXFactory *ITREXFactoryTransactorSession) DeployTREXSuite(_salt string, _tokenDetails ITREXFactoryTokenDetails, _claimDetails ITREXFactoryClaimDetails) (*types.Transaction, error) {
	return _ITREXFactory.Contract.DeployTREXSuite(&_ITREXFactory.TransactOpts, _salt, _tokenDetails, _claimDetails)
}

// RecoverContractOwnership is a paid mutator transaction binding the contract method 0x50b01838.
//
// Solidity: function recoverContractOwnership(address _contract, address _newOwner) returns()
func (_ITREXFactory *ITREXFactoryTransactor) RecoverContractOwnership(opts *bind.TransactOpts, _contract common.Address, _newOwner common.Address) (*types.Transaction, error) {
	return _ITREXFactory.contract.Transact(opts, "recoverContractOwnership", _contract, _newOwner)
}

// RecoverContractOwnership is a paid mutator transaction binding the contract method 0x50b01838.
//
// Solidity: function recoverContractOwnership(address _contract, address _newOwner) returns()
func (_ITREXFactory *ITREXFactorySession) RecoverContractOwnership(_contract common.Address, _newOwner common.Address) (*types.Transaction, error) {
	return _ITREXFactory.Contract.RecoverContractOwnership(&_ITREXFactory.TransactOpts, _contract, _newOwner)
}

// RecoverContractOwnership is a paid mutator transaction binding the contract method 0x50b01838.
//
// Solidity: function recoverContractOwnership(address _contract, address _newOwner) returns()
func (_ITREXFactory *ITREXFactoryTransactorSession) RecoverContractOwnership(_contract common.Address, _newOwner common.Address) (*types.Transaction, error) {
	return _ITREXFactory.Contract.RecoverContractOwnership(&_ITREXFactory.TransactOpts, _contract, _newOwner)
}

// SetIdFactory is a paid mutator transaction binding the contract method 0xccd41cce.
//
// Solidity: function setIdFactory(address _idFactory) returns()
func (_ITREXFactory *ITREXFactoryTransactor) SetIdFactory(opts *bind.TransactOpts, _idFactory common.Address) (*types.Transaction, error) {
	return _ITREXFactory.contract.Transact(opts, "setIdFactory", _idFactory)
}

// SetIdFactory is a paid mutator transaction binding the contract method 0xccd41cce.
//
// Solidity: function setIdFactory(address _idFactory) returns()
func (_ITREXFactory *ITREXFactorySession) SetIdFactory(_idFactory common.Address) (*types.Transaction, error) {
	return _ITREXFactory.Contract.SetIdFactory(&_ITREXFactory.TransactOpts, _idFactory)
}

// SetIdFactory is a paid mutator transaction binding the contract method 0xccd41cce.
//
// Solidity: function setIdFactory(address _idFactory) returns()
func (_ITREXFactory *ITREXFactoryTransactorSession) SetIdFactory(_idFactory common.Address) (*types.Transaction, error) {
	return _ITREXFactory.Contract.SetIdFactory(&_ITREXFactory.TransactOpts, _idFactory)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _implementationAuthority) returns()
func (_ITREXFactory *ITREXFactoryTransactor) SetImplementationAuthority(opts *bind.TransactOpts, _implementationAuthority common.Address) (*types.Transaction, error) {
	return _ITREXFactory.contract.Transact(opts, "setImplementationAuthority", _implementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _implementationAuthority) returns()
func (_ITREXFactory *ITREXFactorySession) SetImplementationAuthority(_implementationAuthority common.Address) (*types.Transaction, error) {
	return _ITREXFactory.Contract.SetImplementationAuthority(&_ITREXFactory.TransactOpts, _implementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _implementationAuthority) returns()
func (_ITREXFactory *ITREXFactoryTransactorSession) SetImplementationAuthority(_implementationAuthority common.Address) (*types.Transaction, error) {
	return _ITREXFactory.Contract.SetImplementationAuthority(&_ITREXFactory.TransactOpts, _implementationAuthority)
}

// ITREXFactoryDeployedIterator is returned from FilterDeployed and is used to iterate over the raw logs and unpacked data for Deployed events raised by the ITREXFactory contract.
type ITREXFactoryDeployedIterator struct {
	Event *ITREXFactoryDeployed // Event containing the contract specifics and raw log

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
func (it *ITREXFactoryDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXFactoryDeployed)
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
		it.Event = new(ITREXFactoryDeployed)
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
func (it *ITREXFactoryDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXFactoryDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXFactoryDeployed represents a Deployed event raised by the ITREXFactory contract.
type ITREXFactoryDeployed struct {
	Addr common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterDeployed is a free log retrieval operation binding the contract event 0xf40fcec21964ffb566044d083b4073f29f7f7929110ea19e1b3ebe375d89055e.
//
// Solidity: event Deployed(address indexed _addr)
func (_ITREXFactory *ITREXFactoryFilterer) FilterDeployed(opts *bind.FilterOpts, _addr []common.Address) (*ITREXFactoryDeployedIterator, error) {

	var _addrRule []interface{}
	for _, _addrItem := range _addr {
		_addrRule = append(_addrRule, _addrItem)
	}

	logs, sub, err := _ITREXFactory.contract.FilterLogs(opts, "Deployed", _addrRule)
	if err != nil {
		return nil, err
	}
	return &ITREXFactoryDeployedIterator{contract: _ITREXFactory.contract, event: "Deployed", logs: logs, sub: sub}, nil
}

// WatchDeployed is a free log subscription operation binding the contract event 0xf40fcec21964ffb566044d083b4073f29f7f7929110ea19e1b3ebe375d89055e.
//
// Solidity: event Deployed(address indexed _addr)
func (_ITREXFactory *ITREXFactoryFilterer) WatchDeployed(opts *bind.WatchOpts, sink chan<- *ITREXFactoryDeployed, _addr []common.Address) (event.Subscription, error) {

	var _addrRule []interface{}
	for _, _addrItem := range _addr {
		_addrRule = append(_addrRule, _addrItem)
	}

	logs, sub, err := _ITREXFactory.contract.WatchLogs(opts, "Deployed", _addrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXFactoryDeployed)
				if err := _ITREXFactory.contract.UnpackLog(event, "Deployed", log); err != nil {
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
func (_ITREXFactory *ITREXFactoryFilterer) ParseDeployed(log types.Log) (*ITREXFactoryDeployed, error) {
	event := new(ITREXFactoryDeployed)
	if err := _ITREXFactory.contract.UnpackLog(event, "Deployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXFactoryIdFactorySetIterator is returned from FilterIdFactorySet and is used to iterate over the raw logs and unpacked data for IdFactorySet events raised by the ITREXFactory contract.
type ITREXFactoryIdFactorySetIterator struct {
	Event *ITREXFactoryIdFactorySet // Event containing the contract specifics and raw log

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
func (it *ITREXFactoryIdFactorySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXFactoryIdFactorySet)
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
		it.Event = new(ITREXFactoryIdFactorySet)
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
func (it *ITREXFactoryIdFactorySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXFactoryIdFactorySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXFactoryIdFactorySet represents a IdFactorySet event raised by the ITREXFactory contract.
type ITREXFactoryIdFactorySet struct {
	IdFactory common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterIdFactorySet is a free log retrieval operation binding the contract event 0xae81f4fee1b2d830e39ae449967642aaa0e5a1771aa200d0a50853010992242c.
//
// Solidity: event IdFactorySet(address _idFactory)
func (_ITREXFactory *ITREXFactoryFilterer) FilterIdFactorySet(opts *bind.FilterOpts) (*ITREXFactoryIdFactorySetIterator, error) {

	logs, sub, err := _ITREXFactory.contract.FilterLogs(opts, "IdFactorySet")
	if err != nil {
		return nil, err
	}
	return &ITREXFactoryIdFactorySetIterator{contract: _ITREXFactory.contract, event: "IdFactorySet", logs: logs, sub: sub}, nil
}

// WatchIdFactorySet is a free log subscription operation binding the contract event 0xae81f4fee1b2d830e39ae449967642aaa0e5a1771aa200d0a50853010992242c.
//
// Solidity: event IdFactorySet(address _idFactory)
func (_ITREXFactory *ITREXFactoryFilterer) WatchIdFactorySet(opts *bind.WatchOpts, sink chan<- *ITREXFactoryIdFactorySet) (event.Subscription, error) {

	logs, sub, err := _ITREXFactory.contract.WatchLogs(opts, "IdFactorySet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXFactoryIdFactorySet)
				if err := _ITREXFactory.contract.UnpackLog(event, "IdFactorySet", log); err != nil {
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

// ParseIdFactorySet is a log parse operation binding the contract event 0xae81f4fee1b2d830e39ae449967642aaa0e5a1771aa200d0a50853010992242c.
//
// Solidity: event IdFactorySet(address _idFactory)
func (_ITREXFactory *ITREXFactoryFilterer) ParseIdFactorySet(log types.Log) (*ITREXFactoryIdFactorySet, error) {
	event := new(ITREXFactoryIdFactorySet)
	if err := _ITREXFactory.contract.UnpackLog(event, "IdFactorySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXFactoryImplementationAuthoritySetIterator is returned from FilterImplementationAuthoritySet and is used to iterate over the raw logs and unpacked data for ImplementationAuthoritySet events raised by the ITREXFactory contract.
type ITREXFactoryImplementationAuthoritySetIterator struct {
	Event *ITREXFactoryImplementationAuthoritySet // Event containing the contract specifics and raw log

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
func (it *ITREXFactoryImplementationAuthoritySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXFactoryImplementationAuthoritySet)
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
		it.Event = new(ITREXFactoryImplementationAuthoritySet)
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
func (it *ITREXFactoryImplementationAuthoritySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXFactoryImplementationAuthoritySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXFactoryImplementationAuthoritySet represents a ImplementationAuthoritySet event raised by the ITREXFactory contract.
type ITREXFactoryImplementationAuthoritySet struct {
	ImplementationAuthority common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterImplementationAuthoritySet is a free log retrieval operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address _implementationAuthority)
func (_ITREXFactory *ITREXFactoryFilterer) FilterImplementationAuthoritySet(opts *bind.FilterOpts) (*ITREXFactoryImplementationAuthoritySetIterator, error) {

	logs, sub, err := _ITREXFactory.contract.FilterLogs(opts, "ImplementationAuthoritySet")
	if err != nil {
		return nil, err
	}
	return &ITREXFactoryImplementationAuthoritySetIterator{contract: _ITREXFactory.contract, event: "ImplementationAuthoritySet", logs: logs, sub: sub}, nil
}

// WatchImplementationAuthoritySet is a free log subscription operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address _implementationAuthority)
func (_ITREXFactory *ITREXFactoryFilterer) WatchImplementationAuthoritySet(opts *bind.WatchOpts, sink chan<- *ITREXFactoryImplementationAuthoritySet) (event.Subscription, error) {

	logs, sub, err := _ITREXFactory.contract.WatchLogs(opts, "ImplementationAuthoritySet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXFactoryImplementationAuthoritySet)
				if err := _ITREXFactory.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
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

// ParseImplementationAuthoritySet is a log parse operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address _implementationAuthority)
func (_ITREXFactory *ITREXFactoryFilterer) ParseImplementationAuthoritySet(log types.Log) (*ITREXFactoryImplementationAuthoritySet, error) {
	event := new(ITREXFactoryImplementationAuthoritySet)
	if err := _ITREXFactory.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ITREXFactoryTREXSuiteDeployedIterator is returned from FilterTREXSuiteDeployed and is used to iterate over the raw logs and unpacked data for TREXSuiteDeployed events raised by the ITREXFactory contract.
type ITREXFactoryTREXSuiteDeployedIterator struct {
	Event *ITREXFactoryTREXSuiteDeployed // Event containing the contract specifics and raw log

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
func (it *ITREXFactoryTREXSuiteDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ITREXFactoryTREXSuiteDeployed)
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
		it.Event = new(ITREXFactoryTREXSuiteDeployed)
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
func (it *ITREXFactoryTREXSuiteDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ITREXFactoryTREXSuiteDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ITREXFactoryTREXSuiteDeployed represents a TREXSuiteDeployed event raised by the ITREXFactory contract.
type ITREXFactoryTREXSuiteDeployed struct {
	Token common.Address
	Ir    common.Address
	Irs   common.Address
	Tir   common.Address
	Ctr   common.Address
	Mc    common.Address
	Salt  common.Hash
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTREXSuiteDeployed is a free log retrieval operation binding the contract event 0x057adae5fa3e9caa8a0d584edff60f61558d33f073412ec2d66d558b739e0a41.
//
// Solidity: event TREXSuiteDeployed(address indexed _token, address _ir, address _irs, address _tir, address _ctr, address _mc, string indexed _salt)
func (_ITREXFactory *ITREXFactoryFilterer) FilterTREXSuiteDeployed(opts *bind.FilterOpts, _token []common.Address, _salt []string) (*ITREXFactoryTREXSuiteDeployedIterator, error) {

	var _tokenRule []interface{}
	for _, _tokenItem := range _token {
		_tokenRule = append(_tokenRule, _tokenItem)
	}

	var _saltRule []interface{}
	for _, _saltItem := range _salt {
		_saltRule = append(_saltRule, _saltItem)
	}

	logs, sub, err := _ITREXFactory.contract.FilterLogs(opts, "TREXSuiteDeployed", _tokenRule, _saltRule)
	if err != nil {
		return nil, err
	}
	return &ITREXFactoryTREXSuiteDeployedIterator{contract: _ITREXFactory.contract, event: "TREXSuiteDeployed", logs: logs, sub: sub}, nil
}

// WatchTREXSuiteDeployed is a free log subscription operation binding the contract event 0x057adae5fa3e9caa8a0d584edff60f61558d33f073412ec2d66d558b739e0a41.
//
// Solidity: event TREXSuiteDeployed(address indexed _token, address _ir, address _irs, address _tir, address _ctr, address _mc, string indexed _salt)
func (_ITREXFactory *ITREXFactoryFilterer) WatchTREXSuiteDeployed(opts *bind.WatchOpts, sink chan<- *ITREXFactoryTREXSuiteDeployed, _token []common.Address, _salt []string) (event.Subscription, error) {

	var _tokenRule []interface{}
	for _, _tokenItem := range _token {
		_tokenRule = append(_tokenRule, _tokenItem)
	}

	var _saltRule []interface{}
	for _, _saltItem := range _salt {
		_saltRule = append(_saltRule, _saltItem)
	}

	logs, sub, err := _ITREXFactory.contract.WatchLogs(opts, "TREXSuiteDeployed", _tokenRule, _saltRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ITREXFactoryTREXSuiteDeployed)
				if err := _ITREXFactory.contract.UnpackLog(event, "TREXSuiteDeployed", log); err != nil {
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

// ParseTREXSuiteDeployed is a log parse operation binding the contract event 0x057adae5fa3e9caa8a0d584edff60f61558d33f073412ec2d66d558b739e0a41.
//
// Solidity: event TREXSuiteDeployed(address indexed _token, address _ir, address _irs, address _tir, address _ctr, address _mc, string indexed _salt)
func (_ITREXFactory *ITREXFactoryFilterer) ParseTREXSuiteDeployed(log types.Log) (*ITREXFactoryTREXSuiteDeployed, error) {
	event := new(ITREXFactoryTREXSuiteDeployed)
	if err := _ITREXFactory.contract.UnpackLog(event, "TREXSuiteDeployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
