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

// IERC735MetaData contains all meta data concerning the IERC735 contract.
var IERC735MetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"claimId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"ClaimAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"claimId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"ClaimChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"claimId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"ClaimRemoved\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_topic\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_scheme\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"_uri\",\"type\":\"string\"}],\"name\":\"addClaim\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"claimRequestId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_claimId\",\"type\":\"bytes32\"}],\"name\":\"getClaim\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_topic\",\"type\":\"uint256\"}],\"name\":\"getClaimIdsByTopic\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"claimIds\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_claimId\",\"type\":\"bytes32\"}],\"name\":\"removeClaim\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IERC735ABI is the input ABI used to generate the binding from.
// Deprecated: Use IERC735MetaData.ABI instead.
var IERC735ABI = IERC735MetaData.ABI

// IERC735 is an auto generated Go binding around an Ethereum contract.
type IERC735 struct {
	IERC735Caller     // Read-only binding to the contract
	IERC735Transactor // Write-only binding to the contract
	IERC735Filterer   // Log filterer for contract events
}

// IERC735Caller is an auto generated read-only Go binding around an Ethereum contract.
type IERC735Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC735Transactor is an auto generated write-only Go binding around an Ethereum contract.
type IERC735Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC735Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IERC735Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC735Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IERC735Session struct {
	Contract     *IERC735          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IERC735CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IERC735CallerSession struct {
	Contract *IERC735Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// IERC735TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IERC735TransactorSession struct {
	Contract     *IERC735Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// IERC735Raw is an auto generated low-level Go binding around an Ethereum contract.
type IERC735Raw struct {
	Contract *IERC735 // Generic contract binding to access the raw methods on
}

// IERC735CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IERC735CallerRaw struct {
	Contract *IERC735Caller // Generic read-only contract binding to access the raw methods on
}

// IERC735TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IERC735TransactorRaw struct {
	Contract *IERC735Transactor // Generic write-only contract binding to access the raw methods on
}

// NewIERC735 creates a new instance of IERC735, bound to a specific deployed contract.
func NewIERC735(address common.Address, backend bind.ContractBackend) (*IERC735, error) {
	contract, err := bindIERC735(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IERC735{IERC735Caller: IERC735Caller{contract: contract}, IERC735Transactor: IERC735Transactor{contract: contract}, IERC735Filterer: IERC735Filterer{contract: contract}}, nil
}

// NewIERC735Caller creates a new read-only instance of IERC735, bound to a specific deployed contract.
func NewIERC735Caller(address common.Address, caller bind.ContractCaller) (*IERC735Caller, error) {
	contract, err := bindIERC735(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IERC735Caller{contract: contract}, nil
}

// NewIERC735Transactor creates a new write-only instance of IERC735, bound to a specific deployed contract.
func NewIERC735Transactor(address common.Address, transactor bind.ContractTransactor) (*IERC735Transactor, error) {
	contract, err := bindIERC735(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IERC735Transactor{contract: contract}, nil
}

// NewIERC735Filterer creates a new log filterer instance of IERC735, bound to a specific deployed contract.
func NewIERC735Filterer(address common.Address, filterer bind.ContractFilterer) (*IERC735Filterer, error) {
	contract, err := bindIERC735(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IERC735Filterer{contract: contract}, nil
}

// bindIERC735 binds a generic wrapper to an already deployed contract.
func bindIERC735(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IERC735MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IERC735 *IERC735Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IERC735.Contract.IERC735Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IERC735 *IERC735Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IERC735.Contract.IERC735Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IERC735 *IERC735Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IERC735.Contract.IERC735Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IERC735 *IERC735CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IERC735.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IERC735 *IERC735TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IERC735.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IERC735 *IERC735TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IERC735.Contract.contract.Transact(opts, method, params...)
}

// GetClaim is a free data retrieval call binding the contract method 0xc9100bcb.
//
// Solidity: function getClaim(bytes32 _claimId) view returns(uint256 topic, uint256 scheme, address issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Caller) GetClaim(opts *bind.CallOpts, _claimId [32]byte) (struct {
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
}, error) {
	var out []interface{}
	err := _IERC735.contract.Call(opts, &out, "getClaim", _claimId)

	outstruct := new(struct {
		Topic     *big.Int
		Scheme    *big.Int
		Issuer    common.Address
		Signature []byte
		Data      []byte
		Uri       string
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Topic = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Scheme = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Issuer = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Signature = *abi.ConvertType(out[3], new([]byte)).(*[]byte)
	outstruct.Data = *abi.ConvertType(out[4], new([]byte)).(*[]byte)
	outstruct.Uri = *abi.ConvertType(out[5], new(string)).(*string)

	return *outstruct, err

}

// GetClaim is a free data retrieval call binding the contract method 0xc9100bcb.
//
// Solidity: function getClaim(bytes32 _claimId) view returns(uint256 topic, uint256 scheme, address issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Session) GetClaim(_claimId [32]byte) (struct {
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
}, error) {
	return _IERC735.Contract.GetClaim(&_IERC735.CallOpts, _claimId)
}

// GetClaim is a free data retrieval call binding the contract method 0xc9100bcb.
//
// Solidity: function getClaim(bytes32 _claimId) view returns(uint256 topic, uint256 scheme, address issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735CallerSession) GetClaim(_claimId [32]byte) (struct {
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
}, error) {
	return _IERC735.Contract.GetClaim(&_IERC735.CallOpts, _claimId)
}

// GetClaimIdsByTopic is a free data retrieval call binding the contract method 0x80e9e9e1.
//
// Solidity: function getClaimIdsByTopic(uint256 _topic) view returns(bytes32[] claimIds)
func (_IERC735 *IERC735Caller) GetClaimIdsByTopic(opts *bind.CallOpts, _topic *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _IERC735.contract.Call(opts, &out, "getClaimIdsByTopic", _topic)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetClaimIdsByTopic is a free data retrieval call binding the contract method 0x80e9e9e1.
//
// Solidity: function getClaimIdsByTopic(uint256 _topic) view returns(bytes32[] claimIds)
func (_IERC735 *IERC735Session) GetClaimIdsByTopic(_topic *big.Int) ([][32]byte, error) {
	return _IERC735.Contract.GetClaimIdsByTopic(&_IERC735.CallOpts, _topic)
}

// GetClaimIdsByTopic is a free data retrieval call binding the contract method 0x80e9e9e1.
//
// Solidity: function getClaimIdsByTopic(uint256 _topic) view returns(bytes32[] claimIds)
func (_IERC735 *IERC735CallerSession) GetClaimIdsByTopic(_topic *big.Int) ([][32]byte, error) {
	return _IERC735.Contract.GetClaimIdsByTopic(&_IERC735.CallOpts, _topic)
}

// AddClaim is a paid mutator transaction binding the contract method 0xb1a34e0d.
//
// Solidity: function addClaim(uint256 _topic, uint256 _scheme, address issuer, bytes _signature, bytes _data, string _uri) returns(bytes32 claimRequestId)
func (_IERC735 *IERC735Transactor) AddClaim(opts *bind.TransactOpts, _topic *big.Int, _scheme *big.Int, issuer common.Address, _signature []byte, _data []byte, _uri string) (*types.Transaction, error) {
	return _IERC735.contract.Transact(opts, "addClaim", _topic, _scheme, issuer, _signature, _data, _uri)
}

// AddClaim is a paid mutator transaction binding the contract method 0xb1a34e0d.
//
// Solidity: function addClaim(uint256 _topic, uint256 _scheme, address issuer, bytes _signature, bytes _data, string _uri) returns(bytes32 claimRequestId)
func (_IERC735 *IERC735Session) AddClaim(_topic *big.Int, _scheme *big.Int, issuer common.Address, _signature []byte, _data []byte, _uri string) (*types.Transaction, error) {
	return _IERC735.Contract.AddClaim(&_IERC735.TransactOpts, _topic, _scheme, issuer, _signature, _data, _uri)
}

// AddClaim is a paid mutator transaction binding the contract method 0xb1a34e0d.
//
// Solidity: function addClaim(uint256 _topic, uint256 _scheme, address issuer, bytes _signature, bytes _data, string _uri) returns(bytes32 claimRequestId)
func (_IERC735 *IERC735TransactorSession) AddClaim(_topic *big.Int, _scheme *big.Int, issuer common.Address, _signature []byte, _data []byte, _uri string) (*types.Transaction, error) {
	return _IERC735.Contract.AddClaim(&_IERC735.TransactOpts, _topic, _scheme, issuer, _signature, _data, _uri)
}

// RemoveClaim is a paid mutator transaction binding the contract method 0x4eee424a.
//
// Solidity: function removeClaim(bytes32 _claimId) returns(bool success)
func (_IERC735 *IERC735Transactor) RemoveClaim(opts *bind.TransactOpts, _claimId [32]byte) (*types.Transaction, error) {
	return _IERC735.contract.Transact(opts, "removeClaim", _claimId)
}

// RemoveClaim is a paid mutator transaction binding the contract method 0x4eee424a.
//
// Solidity: function removeClaim(bytes32 _claimId) returns(bool success)
func (_IERC735 *IERC735Session) RemoveClaim(_claimId [32]byte) (*types.Transaction, error) {
	return _IERC735.Contract.RemoveClaim(&_IERC735.TransactOpts, _claimId)
}

// RemoveClaim is a paid mutator transaction binding the contract method 0x4eee424a.
//
// Solidity: function removeClaim(bytes32 _claimId) returns(bool success)
func (_IERC735 *IERC735TransactorSession) RemoveClaim(_claimId [32]byte) (*types.Transaction, error) {
	return _IERC735.Contract.RemoveClaim(&_IERC735.TransactOpts, _claimId)
}

// IERC735ClaimAddedIterator is returned from FilterClaimAdded and is used to iterate over the raw logs and unpacked data for ClaimAdded events raised by the IERC735 contract.
type IERC735ClaimAddedIterator struct {
	Event *IERC735ClaimAdded // Event containing the contract specifics and raw log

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
func (it *IERC735ClaimAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IERC735ClaimAdded)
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
		it.Event = new(IERC735ClaimAdded)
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
func (it *IERC735ClaimAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IERC735ClaimAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IERC735ClaimAdded represents a ClaimAdded event raised by the IERC735 contract.
type IERC735ClaimAdded struct {
	ClaimId   [32]byte
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterClaimAdded is a free log retrieval operation binding the contract event 0x46149b18aa084502c3f12bc75e19eda8bda8d102b82cce8474677a6d0d5f43c5.
//
// Solidity: event ClaimAdded(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) FilterClaimAdded(opts *bind.FilterOpts, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (*IERC735ClaimAddedIterator, error) {

	var claimIdRule []interface{}
	for _, claimIdItem := range claimId {
		claimIdRule = append(claimIdRule, claimIdItem)
	}
	var topicRule []interface{}
	for _, topicItem := range topic {
		topicRule = append(topicRule, topicItem)
	}

	var issuerRule []interface{}
	for _, issuerItem := range issuer {
		issuerRule = append(issuerRule, issuerItem)
	}

	logs, sub, err := _IERC735.contract.FilterLogs(opts, "ClaimAdded", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return &IERC735ClaimAddedIterator{contract: _IERC735.contract, event: "ClaimAdded", logs: logs, sub: sub}, nil
}

// WatchClaimAdded is a free log subscription operation binding the contract event 0x46149b18aa084502c3f12bc75e19eda8bda8d102b82cce8474677a6d0d5f43c5.
//
// Solidity: event ClaimAdded(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) WatchClaimAdded(opts *bind.WatchOpts, sink chan<- *IERC735ClaimAdded, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (event.Subscription, error) {

	var claimIdRule []interface{}
	for _, claimIdItem := range claimId {
		claimIdRule = append(claimIdRule, claimIdItem)
	}
	var topicRule []interface{}
	for _, topicItem := range topic {
		topicRule = append(topicRule, topicItem)
	}

	var issuerRule []interface{}
	for _, issuerItem := range issuer {
		issuerRule = append(issuerRule, issuerItem)
	}

	logs, sub, err := _IERC735.contract.WatchLogs(opts, "ClaimAdded", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IERC735ClaimAdded)
				if err := _IERC735.contract.UnpackLog(event, "ClaimAdded", log); err != nil {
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

// ParseClaimAdded is a log parse operation binding the contract event 0x46149b18aa084502c3f12bc75e19eda8bda8d102b82cce8474677a6d0d5f43c5.
//
// Solidity: event ClaimAdded(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) ParseClaimAdded(log types.Log) (*IERC735ClaimAdded, error) {
	event := new(IERC735ClaimAdded)
	if err := _IERC735.contract.UnpackLog(event, "ClaimAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IERC735ClaimChangedIterator is returned from FilterClaimChanged and is used to iterate over the raw logs and unpacked data for ClaimChanged events raised by the IERC735 contract.
type IERC735ClaimChangedIterator struct {
	Event *IERC735ClaimChanged // Event containing the contract specifics and raw log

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
func (it *IERC735ClaimChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IERC735ClaimChanged)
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
		it.Event = new(IERC735ClaimChanged)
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
func (it *IERC735ClaimChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IERC735ClaimChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IERC735ClaimChanged represents a ClaimChanged event raised by the IERC735 contract.
type IERC735ClaimChanged struct {
	ClaimId   [32]byte
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterClaimChanged is a free log retrieval operation binding the contract event 0x3bab293fc00db832d7619a9299914251b8747c036867ec056cbd506f60135b13.
//
// Solidity: event ClaimChanged(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) FilterClaimChanged(opts *bind.FilterOpts, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (*IERC735ClaimChangedIterator, error) {

	var claimIdRule []interface{}
	for _, claimIdItem := range claimId {
		claimIdRule = append(claimIdRule, claimIdItem)
	}
	var topicRule []interface{}
	for _, topicItem := range topic {
		topicRule = append(topicRule, topicItem)
	}

	var issuerRule []interface{}
	for _, issuerItem := range issuer {
		issuerRule = append(issuerRule, issuerItem)
	}

	logs, sub, err := _IERC735.contract.FilterLogs(opts, "ClaimChanged", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return &IERC735ClaimChangedIterator{contract: _IERC735.contract, event: "ClaimChanged", logs: logs, sub: sub}, nil
}

// WatchClaimChanged is a free log subscription operation binding the contract event 0x3bab293fc00db832d7619a9299914251b8747c036867ec056cbd506f60135b13.
//
// Solidity: event ClaimChanged(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) WatchClaimChanged(opts *bind.WatchOpts, sink chan<- *IERC735ClaimChanged, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (event.Subscription, error) {

	var claimIdRule []interface{}
	for _, claimIdItem := range claimId {
		claimIdRule = append(claimIdRule, claimIdItem)
	}
	var topicRule []interface{}
	for _, topicItem := range topic {
		topicRule = append(topicRule, topicItem)
	}

	var issuerRule []interface{}
	for _, issuerItem := range issuer {
		issuerRule = append(issuerRule, issuerItem)
	}

	logs, sub, err := _IERC735.contract.WatchLogs(opts, "ClaimChanged", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IERC735ClaimChanged)
				if err := _IERC735.contract.UnpackLog(event, "ClaimChanged", log); err != nil {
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

// ParseClaimChanged is a log parse operation binding the contract event 0x3bab293fc00db832d7619a9299914251b8747c036867ec056cbd506f60135b13.
//
// Solidity: event ClaimChanged(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) ParseClaimChanged(log types.Log) (*IERC735ClaimChanged, error) {
	event := new(IERC735ClaimChanged)
	if err := _IERC735.contract.UnpackLog(event, "ClaimChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IERC735ClaimRemovedIterator is returned from FilterClaimRemoved and is used to iterate over the raw logs and unpacked data for ClaimRemoved events raised by the IERC735 contract.
type IERC735ClaimRemovedIterator struct {
	Event *IERC735ClaimRemoved // Event containing the contract specifics and raw log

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
func (it *IERC735ClaimRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IERC735ClaimRemoved)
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
		it.Event = new(IERC735ClaimRemoved)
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
func (it *IERC735ClaimRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IERC735ClaimRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IERC735ClaimRemoved represents a ClaimRemoved event raised by the IERC735 contract.
type IERC735ClaimRemoved struct {
	ClaimId   [32]byte
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterClaimRemoved is a free log retrieval operation binding the contract event 0x3cf57863a89432c61c4a27073c6ee39e8a764bff5a05aebfbcdcdc80b2e6130a.
//
// Solidity: event ClaimRemoved(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) FilterClaimRemoved(opts *bind.FilterOpts, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (*IERC735ClaimRemovedIterator, error) {

	var claimIdRule []interface{}
	for _, claimIdItem := range claimId {
		claimIdRule = append(claimIdRule, claimIdItem)
	}
	var topicRule []interface{}
	for _, topicItem := range topic {
		topicRule = append(topicRule, topicItem)
	}

	var issuerRule []interface{}
	for _, issuerItem := range issuer {
		issuerRule = append(issuerRule, issuerItem)
	}

	logs, sub, err := _IERC735.contract.FilterLogs(opts, "ClaimRemoved", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return &IERC735ClaimRemovedIterator{contract: _IERC735.contract, event: "ClaimRemoved", logs: logs, sub: sub}, nil
}

// WatchClaimRemoved is a free log subscription operation binding the contract event 0x3cf57863a89432c61c4a27073c6ee39e8a764bff5a05aebfbcdcdc80b2e6130a.
//
// Solidity: event ClaimRemoved(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) WatchClaimRemoved(opts *bind.WatchOpts, sink chan<- *IERC735ClaimRemoved, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (event.Subscription, error) {

	var claimIdRule []interface{}
	for _, claimIdItem := range claimId {
		claimIdRule = append(claimIdRule, claimIdItem)
	}
	var topicRule []interface{}
	for _, topicItem := range topic {
		topicRule = append(topicRule, topicItem)
	}

	var issuerRule []interface{}
	for _, issuerItem := range issuer {
		issuerRule = append(issuerRule, issuerItem)
	}

	logs, sub, err := _IERC735.contract.WatchLogs(opts, "ClaimRemoved", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IERC735ClaimRemoved)
				if err := _IERC735.contract.UnpackLog(event, "ClaimRemoved", log); err != nil {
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

// ParseClaimRemoved is a log parse operation binding the contract event 0x3cf57863a89432c61c4a27073c6ee39e8a764bff5a05aebfbcdcdc80b2e6130a.
//
// Solidity: event ClaimRemoved(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IERC735 *IERC735Filterer) ParseClaimRemoved(log types.Log) (*IERC735ClaimRemoved, error) {
	event := new(IERC735ClaimRemoved)
	if err := _IERC735.contract.UnpackLog(event, "ClaimRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
