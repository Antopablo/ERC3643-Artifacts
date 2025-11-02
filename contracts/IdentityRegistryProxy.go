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

// IdentityRegistryProxyMetaData contains all meta data concerning the IdentityRegistryProxy contract.
var IdentityRegistryProxyMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementationAuthority\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_trustedIssuersRegistry\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_claimTopicsRegistry\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_identityStorage\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_implementationAuthority\",\"type\":\"address\"}],\"name\":\"ImplementationAuthoritySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"getImplementationAuthority\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newImplementationAuthority\",\"type\":\"address\"}],\"name\":\"setImplementationAuthority\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b506040516109f73803806109f783398101604081905261002f916102a7565b6001600160a01b0384161580159061004f57506001600160a01b03831615155b801561006357506001600160a01b03821615155b801561007757506001600160a01b03811615155b6100c85760405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f20616464726573730060448201526064015b60405180910390fd5b6100de846000805160206109d783398151915255565b6040516001600160a01b038516907f3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b890600090a2600061012a6000805160206109d78339815191525490565b6001600160a01b0316631ee9ce8b6040518163ffffffff1660e01b8152600401602060405180830381865afa158015610167573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061018b91906102fb565b6040516001600160a01b0386811660248301528581166044830152848116606483015291925060009183169060840160408051601f198184030181529181526020820180516001600160e01b031663184b955960e01b179052516101ef919061031d565b600060405180830381855af49150503d806000811461022a576040519150601f19603f3d011682016040523d82523d6000602084013e61022f565b606091505b50509050806102805760405162461bcd60e51b815260206004820152601660248201527f496e697469616c697a6174696f6e206661696c65642e0000000000000000000060448201526064016100bf565b50505050505061034c565b80516001600160a01b03811681146102a257600080fd5b919050565b600080600080608085870312156102bd57600080fd5b6102c68561028b565b93506102d46020860161028b565b92506102e26040860161028b565b91506102f06060860161028b565b905092959194509250565b60006020828403121561030d57600080fd5b6103168261028b565b9392505050565b6000825160005b8181101561033e5760208186018101518583015201610324565b506000920191825250919050565b61067c8061035b6000396000f3fe6080604052600436106100295760003560e01c80632d5f1187146100e157806392dd9d651461012c575b60006100537f821f3e4d3d679f19eacc940c87acf846ea6eae24a63058ea750304437a62aafc5490565b6001600160a01b0316631ee9ce8b6040518163ffffffff1660e01b8152600401602060405180830381865afa158015610090573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906100b49190610605565b90503660008037600080366000846127105a03f43d806000803e8180156100da57816000f35b816000fd5b005b3480156100ed57600080fd5b507f821f3e4d3d679f19eacc940c87acf846ea6eae24a63058ea750304437a62aafc546040516001600160a01b03909116815260200160405180910390f35b34801561013857600080fd5b506100df610147366004610629565b7f821f3e4d3d679f19eacc940c87acf846ea6eae24a63058ea750304437a62aafc546001600160a01b0316336001600160a01b0316146101f45760405162461bcd60e51b815260206004820152602d60248201527f6f6e6c792063757272656e7420696d706c656d656e746174696f6e417574686f60448201527f726974792063616e2063616c6c0000000000000000000000000000000000000060648201526084015b60405180910390fd5b6001600160a01b03811661024a5760405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f20616464726573730060448201526064016101eb565b60006001600160a01b0316816001600160a01b031663709bc7f36040518163ffffffff1660e01b8152600401602060405180830381865afa158015610293573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906102b79190610605565b6001600160a01b031614158015610342575060006001600160a01b0316816001600160a01b0316636ff6e83f6040518163ffffffff1660e01b8152600401602060405180830381865afa158015610312573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906103369190610605565b6001600160a01b031614155b80156103c2575060006001600160a01b0316816001600160a01b0316631ee9ce8b6040518163ffffffff1660e01b8152600401602060405180830381865afa158015610392573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906103b69190610605565b6001600160a01b031614155b8015610442575060006001600160a01b0316816001600160a01b0316639e3e7bb96040518163ffffffff1660e01b8152600401602060405180830381865afa158015610412573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906104369190610605565b6001600160a01b031614155b80156104c2575060006001600160a01b0316816001600160a01b03166361f898256040518163ffffffff1660e01b8152600401602060405180830381865afa158015610492573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906104b69190610605565b6001600160a01b031614155b8015610542575060006001600160a01b0316816001600160a01b031663fedcc0526040518163ffffffff1660e01b8152600401602060405180830381865afa158015610512573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906105369190610605565b6001600160a01b031614155b61058e5760405162461bcd60e51b815260206004820181905260248201527f696e76616c696420496d706c656d656e746174696f6e20417574686f7269747960448201526064016101eb565b6105b6817f821f3e4d3d679f19eacc940c87acf846ea6eae24a63058ea750304437a62aafc55565b6040516001600160a01b038216907f3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b890600090a250565b6001600160a01b038116811461060257600080fd5b50565b60006020828403121561061757600080fd5b8151610622816105ed565b9392505050565b60006020828403121561063b57600080fd5b8135610622816105ed56fea26469706673582212205c3bb0d29e5bbc3607d80486fdb11035179826b7af1f43820e1f31a4d57dea3a64736f6c63430008110033821f3e4d3d679f19eacc940c87acf846ea6eae24a63058ea750304437a62aafc",
}

// IdentityRegistryProxyABI is the input ABI used to generate the binding from.
// Deprecated: Use IdentityRegistryProxyMetaData.ABI instead.
var IdentityRegistryProxyABI = IdentityRegistryProxyMetaData.ABI

// IdentityRegistryProxyBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use IdentityRegistryProxyMetaData.Bin instead.
var IdentityRegistryProxyBin = IdentityRegistryProxyMetaData.Bin

// DeployIdentityRegistryProxy deploys a new Ethereum contract, binding an instance of IdentityRegistryProxy to it.
func DeployIdentityRegistryProxy(auth *bind.TransactOpts, backend bind.ContractBackend, implementationAuthority common.Address, _trustedIssuersRegistry common.Address, _claimTopicsRegistry common.Address, _identityStorage common.Address) (common.Address, *types.Transaction, *IdentityRegistryProxy, error) {
	parsed, err := IdentityRegistryProxyMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(IdentityRegistryProxyBin), backend, implementationAuthority, _trustedIssuersRegistry, _claimTopicsRegistry, _identityStorage)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &IdentityRegistryProxy{IdentityRegistryProxyCaller: IdentityRegistryProxyCaller{contract: contract}, IdentityRegistryProxyTransactor: IdentityRegistryProxyTransactor{contract: contract}, IdentityRegistryProxyFilterer: IdentityRegistryProxyFilterer{contract: contract}}, nil
}

// IdentityRegistryProxy is an auto generated Go binding around an Ethereum contract.
type IdentityRegistryProxy struct {
	IdentityRegistryProxyCaller     // Read-only binding to the contract
	IdentityRegistryProxyTransactor // Write-only binding to the contract
	IdentityRegistryProxyFilterer   // Log filterer for contract events
}

// IdentityRegistryProxyCaller is an auto generated read-only Go binding around an Ethereum contract.
type IdentityRegistryProxyCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IdentityRegistryProxyTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IdentityRegistryProxyTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IdentityRegistryProxyFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IdentityRegistryProxyFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IdentityRegistryProxySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IdentityRegistryProxySession struct {
	Contract     *IdentityRegistryProxy // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// IdentityRegistryProxyCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IdentityRegistryProxyCallerSession struct {
	Contract *IdentityRegistryProxyCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// IdentityRegistryProxyTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IdentityRegistryProxyTransactorSession struct {
	Contract     *IdentityRegistryProxyTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// IdentityRegistryProxyRaw is an auto generated low-level Go binding around an Ethereum contract.
type IdentityRegistryProxyRaw struct {
	Contract *IdentityRegistryProxy // Generic contract binding to access the raw methods on
}

// IdentityRegistryProxyCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IdentityRegistryProxyCallerRaw struct {
	Contract *IdentityRegistryProxyCaller // Generic read-only contract binding to access the raw methods on
}

// IdentityRegistryProxyTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IdentityRegistryProxyTransactorRaw struct {
	Contract *IdentityRegistryProxyTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIdentityRegistryProxy creates a new instance of IdentityRegistryProxy, bound to a specific deployed contract.
func NewIdentityRegistryProxy(address common.Address, backend bind.ContractBackend) (*IdentityRegistryProxy, error) {
	contract, err := bindIdentityRegistryProxy(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryProxy{IdentityRegistryProxyCaller: IdentityRegistryProxyCaller{contract: contract}, IdentityRegistryProxyTransactor: IdentityRegistryProxyTransactor{contract: contract}, IdentityRegistryProxyFilterer: IdentityRegistryProxyFilterer{contract: contract}}, nil
}

// NewIdentityRegistryProxyCaller creates a new read-only instance of IdentityRegistryProxy, bound to a specific deployed contract.
func NewIdentityRegistryProxyCaller(address common.Address, caller bind.ContractCaller) (*IdentityRegistryProxyCaller, error) {
	contract, err := bindIdentityRegistryProxy(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryProxyCaller{contract: contract}, nil
}

// NewIdentityRegistryProxyTransactor creates a new write-only instance of IdentityRegistryProxy, bound to a specific deployed contract.
func NewIdentityRegistryProxyTransactor(address common.Address, transactor bind.ContractTransactor) (*IdentityRegistryProxyTransactor, error) {
	contract, err := bindIdentityRegistryProxy(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryProxyTransactor{contract: contract}, nil
}

// NewIdentityRegistryProxyFilterer creates a new log filterer instance of IdentityRegistryProxy, bound to a specific deployed contract.
func NewIdentityRegistryProxyFilterer(address common.Address, filterer bind.ContractFilterer) (*IdentityRegistryProxyFilterer, error) {
	contract, err := bindIdentityRegistryProxy(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryProxyFilterer{contract: contract}, nil
}

// bindIdentityRegistryProxy binds a generic wrapper to an already deployed contract.
func bindIdentityRegistryProxy(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IdentityRegistryProxyMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IdentityRegistryProxy *IdentityRegistryProxyRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IdentityRegistryProxy.Contract.IdentityRegistryProxyCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IdentityRegistryProxy *IdentityRegistryProxyRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.IdentityRegistryProxyTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IdentityRegistryProxy *IdentityRegistryProxyRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.IdentityRegistryProxyTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IdentityRegistryProxy *IdentityRegistryProxyCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IdentityRegistryProxy.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IdentityRegistryProxy *IdentityRegistryProxyTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IdentityRegistryProxy *IdentityRegistryProxyTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.contract.Transact(opts, method, params...)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_IdentityRegistryProxy *IdentityRegistryProxyCaller) GetImplementationAuthority(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IdentityRegistryProxy.contract.Call(opts, &out, "getImplementationAuthority")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_IdentityRegistryProxy *IdentityRegistryProxySession) GetImplementationAuthority() (common.Address, error) {
	return _IdentityRegistryProxy.Contract.GetImplementationAuthority(&_IdentityRegistryProxy.CallOpts)
}

// GetImplementationAuthority is a free data retrieval call binding the contract method 0x2d5f1187.
//
// Solidity: function getImplementationAuthority() view returns(address)
func (_IdentityRegistryProxy *IdentityRegistryProxyCallerSession) GetImplementationAuthority() (common.Address, error) {
	return _IdentityRegistryProxy.Contract.GetImplementationAuthority(&_IdentityRegistryProxy.CallOpts)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_IdentityRegistryProxy *IdentityRegistryProxyTransactor) SetImplementationAuthority(opts *bind.TransactOpts, _newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _IdentityRegistryProxy.contract.Transact(opts, "setImplementationAuthority", _newImplementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_IdentityRegistryProxy *IdentityRegistryProxySession) SetImplementationAuthority(_newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.SetImplementationAuthority(&_IdentityRegistryProxy.TransactOpts, _newImplementationAuthority)
}

// SetImplementationAuthority is a paid mutator transaction binding the contract method 0x92dd9d65.
//
// Solidity: function setImplementationAuthority(address _newImplementationAuthority) returns()
func (_IdentityRegistryProxy *IdentityRegistryProxyTransactorSession) SetImplementationAuthority(_newImplementationAuthority common.Address) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.SetImplementationAuthority(&_IdentityRegistryProxy.TransactOpts, _newImplementationAuthority)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_IdentityRegistryProxy *IdentityRegistryProxyTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _IdentityRegistryProxy.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_IdentityRegistryProxy *IdentityRegistryProxySession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.Fallback(&_IdentityRegistryProxy.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_IdentityRegistryProxy *IdentityRegistryProxyTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _IdentityRegistryProxy.Contract.Fallback(&_IdentityRegistryProxy.TransactOpts, calldata)
}

// IdentityRegistryProxyImplementationAuthoritySetIterator is returned from FilterImplementationAuthoritySet and is used to iterate over the raw logs and unpacked data for ImplementationAuthoritySet events raised by the IdentityRegistryProxy contract.
type IdentityRegistryProxyImplementationAuthoritySetIterator struct {
	Event *IdentityRegistryProxyImplementationAuthoritySet // Event containing the contract specifics and raw log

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
func (it *IdentityRegistryProxyImplementationAuthoritySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IdentityRegistryProxyImplementationAuthoritySet)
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
		it.Event = new(IdentityRegistryProxyImplementationAuthoritySet)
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
func (it *IdentityRegistryProxyImplementationAuthoritySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IdentityRegistryProxyImplementationAuthoritySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IdentityRegistryProxyImplementationAuthoritySet represents a ImplementationAuthoritySet event raised by the IdentityRegistryProxy contract.
type IdentityRegistryProxyImplementationAuthoritySet struct {
	ImplementationAuthority common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterImplementationAuthoritySet is a free log retrieval operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_IdentityRegistryProxy *IdentityRegistryProxyFilterer) FilterImplementationAuthoritySet(opts *bind.FilterOpts, _implementationAuthority []common.Address) (*IdentityRegistryProxyImplementationAuthoritySetIterator, error) {

	var _implementationAuthorityRule []interface{}
	for _, _implementationAuthorityItem := range _implementationAuthority {
		_implementationAuthorityRule = append(_implementationAuthorityRule, _implementationAuthorityItem)
	}

	logs, sub, err := _IdentityRegistryProxy.contract.FilterLogs(opts, "ImplementationAuthoritySet", _implementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryProxyImplementationAuthoritySetIterator{contract: _IdentityRegistryProxy.contract, event: "ImplementationAuthoritySet", logs: logs, sub: sub}, nil
}

// WatchImplementationAuthoritySet is a free log subscription operation binding the contract event 0x3b1074392ed8e8424715d0dda2197eede67080b377fc8370e26f3e882207f6b8.
//
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_IdentityRegistryProxy *IdentityRegistryProxyFilterer) WatchImplementationAuthoritySet(opts *bind.WatchOpts, sink chan<- *IdentityRegistryProxyImplementationAuthoritySet, _implementationAuthority []common.Address) (event.Subscription, error) {

	var _implementationAuthorityRule []interface{}
	for _, _implementationAuthorityItem := range _implementationAuthority {
		_implementationAuthorityRule = append(_implementationAuthorityRule, _implementationAuthorityItem)
	}

	logs, sub, err := _IdentityRegistryProxy.contract.WatchLogs(opts, "ImplementationAuthoritySet", _implementationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IdentityRegistryProxyImplementationAuthoritySet)
				if err := _IdentityRegistryProxy.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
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
// Solidity: event ImplementationAuthoritySet(address indexed _implementationAuthority)
func (_IdentityRegistryProxy *IdentityRegistryProxyFilterer) ParseImplementationAuthoritySet(log types.Log) (*IdentityRegistryProxyImplementationAuthoritySet, error) {
	event := new(IdentityRegistryProxyImplementationAuthoritySet)
	if err := _IdentityRegistryProxy.contract.UnpackLog(event, "ImplementationAuthoritySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IdentityRegistryProxyInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the IdentityRegistryProxy contract.
type IdentityRegistryProxyInitializedIterator struct {
	Event *IdentityRegistryProxyInitialized // Event containing the contract specifics and raw log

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
func (it *IdentityRegistryProxyInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IdentityRegistryProxyInitialized)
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
		it.Event = new(IdentityRegistryProxyInitialized)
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
func (it *IdentityRegistryProxyInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IdentityRegistryProxyInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IdentityRegistryProxyInitialized represents a Initialized event raised by the IdentityRegistryProxy contract.
type IdentityRegistryProxyInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_IdentityRegistryProxy *IdentityRegistryProxyFilterer) FilterInitialized(opts *bind.FilterOpts) (*IdentityRegistryProxyInitializedIterator, error) {

	logs, sub, err := _IdentityRegistryProxy.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &IdentityRegistryProxyInitializedIterator{contract: _IdentityRegistryProxy.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_IdentityRegistryProxy *IdentityRegistryProxyFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *IdentityRegistryProxyInitialized) (event.Subscription, error) {

	logs, sub, err := _IdentityRegistryProxy.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IdentityRegistryProxyInitialized)
				if err := _IdentityRegistryProxy.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_IdentityRegistryProxy *IdentityRegistryProxyFilterer) ParseInitialized(log types.Log) (*IdentityRegistryProxyInitialized, error) {
	event := new(IdentityRegistryProxyInitialized)
	if err := _IdentityRegistryProxy.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
