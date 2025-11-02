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

// IClaimIssuerMetaData contains all meta data concerning the IClaimIssuer contract.
var IClaimIssuerMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"executionId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"Approved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"claimId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"ClaimAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"claimId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"ClaimChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"claimId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"ClaimRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"ClaimRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"executionId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"Executed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"executionId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"ExecutionFailed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"executionId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"ExecutionRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"purpose\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"keyType\",\"type\":\"uint256\"}],\"name\":\"KeyAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"purpose\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"keyType\",\"type\":\"uint256\"}],\"name\":\"KeyRemoved\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_topic\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_scheme\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_signature\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"_uri\",\"type\":\"string\"}],\"name\":\"addClaim\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"claimRequestId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_purpose\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_keyType\",\"type\":\"uint256\"}],\"name\":\"addKey\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_approve\",\"type\":\"bool\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"}],\"name\":\"execute\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"executionId\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_claimId\",\"type\":\"bytes32\"}],\"name\":\"getClaim\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"topic\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"scheme\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"issuer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_topic\",\"type\":\"uint256\"}],\"name\":\"getClaimIdsByTopic\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"claimIds\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"getKey\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"purposes\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"keyType\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"getKeyPurposes\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"_purposes\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_purpose\",\"type\":\"uint256\"}],\"name\":\"getKeysByPurpose\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"keys\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_sig\",\"type\":\"bytes\"}],\"name\":\"isClaimRevoked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIIdentity\",\"name\":\"_identity\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"claimTopic\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"sig\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"isClaimValid\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_purpose\",\"type\":\"uint256\"}],\"name\":\"keyHasPurpose\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_claimId\",\"type\":\"bytes32\"}],\"name\":\"removeClaim\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_purpose\",\"type\":\"uint256\"}],\"name\":\"removeKey\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_claimId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_identity\",\"type\":\"address\"}],\"name\":\"revokeClaim\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"revokeClaimBySignature\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IClaimIssuerABI is the input ABI used to generate the binding from.
// Deprecated: Use IClaimIssuerMetaData.ABI instead.
var IClaimIssuerABI = IClaimIssuerMetaData.ABI

// IClaimIssuer is an auto generated Go binding around an Ethereum contract.
type IClaimIssuer struct {
	IClaimIssuerCaller     // Read-only binding to the contract
	IClaimIssuerTransactor // Write-only binding to the contract
	IClaimIssuerFilterer   // Log filterer for contract events
}

// IClaimIssuerCaller is an auto generated read-only Go binding around an Ethereum contract.
type IClaimIssuerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IClaimIssuerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IClaimIssuerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IClaimIssuerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IClaimIssuerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IClaimIssuerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IClaimIssuerSession struct {
	Contract     *IClaimIssuer     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IClaimIssuerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IClaimIssuerCallerSession struct {
	Contract *IClaimIssuerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// IClaimIssuerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IClaimIssuerTransactorSession struct {
	Contract     *IClaimIssuerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// IClaimIssuerRaw is an auto generated low-level Go binding around an Ethereum contract.
type IClaimIssuerRaw struct {
	Contract *IClaimIssuer // Generic contract binding to access the raw methods on
}

// IClaimIssuerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IClaimIssuerCallerRaw struct {
	Contract *IClaimIssuerCaller // Generic read-only contract binding to access the raw methods on
}

// IClaimIssuerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IClaimIssuerTransactorRaw struct {
	Contract *IClaimIssuerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIClaimIssuer creates a new instance of IClaimIssuer, bound to a specific deployed contract.
func NewIClaimIssuer(address common.Address, backend bind.ContractBackend) (*IClaimIssuer, error) {
	contract, err := bindIClaimIssuer(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuer{IClaimIssuerCaller: IClaimIssuerCaller{contract: contract}, IClaimIssuerTransactor: IClaimIssuerTransactor{contract: contract}, IClaimIssuerFilterer: IClaimIssuerFilterer{contract: contract}}, nil
}

// NewIClaimIssuerCaller creates a new read-only instance of IClaimIssuer, bound to a specific deployed contract.
func NewIClaimIssuerCaller(address common.Address, caller bind.ContractCaller) (*IClaimIssuerCaller, error) {
	contract, err := bindIClaimIssuer(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerCaller{contract: contract}, nil
}

// NewIClaimIssuerTransactor creates a new write-only instance of IClaimIssuer, bound to a specific deployed contract.
func NewIClaimIssuerTransactor(address common.Address, transactor bind.ContractTransactor) (*IClaimIssuerTransactor, error) {
	contract, err := bindIClaimIssuer(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerTransactor{contract: contract}, nil
}

// NewIClaimIssuerFilterer creates a new log filterer instance of IClaimIssuer, bound to a specific deployed contract.
func NewIClaimIssuerFilterer(address common.Address, filterer bind.ContractFilterer) (*IClaimIssuerFilterer, error) {
	contract, err := bindIClaimIssuer(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerFilterer{contract: contract}, nil
}

// bindIClaimIssuer binds a generic wrapper to an already deployed contract.
func bindIClaimIssuer(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IClaimIssuerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IClaimIssuer *IClaimIssuerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IClaimIssuer.Contract.IClaimIssuerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IClaimIssuer *IClaimIssuerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.IClaimIssuerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IClaimIssuer *IClaimIssuerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.IClaimIssuerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IClaimIssuer *IClaimIssuerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IClaimIssuer.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IClaimIssuer *IClaimIssuerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IClaimIssuer *IClaimIssuerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.contract.Transact(opts, method, params...)
}

// GetClaim is a free data retrieval call binding the contract method 0xc9100bcb.
//
// Solidity: function getClaim(bytes32 _claimId) view returns(uint256 topic, uint256 scheme, address issuer, bytes signature, bytes data, string uri)
func (_IClaimIssuer *IClaimIssuerCaller) GetClaim(opts *bind.CallOpts, _claimId [32]byte) (struct {
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
}, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "getClaim", _claimId)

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
func (_IClaimIssuer *IClaimIssuerSession) GetClaim(_claimId [32]byte) (struct {
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
}, error) {
	return _IClaimIssuer.Contract.GetClaim(&_IClaimIssuer.CallOpts, _claimId)
}

// GetClaim is a free data retrieval call binding the contract method 0xc9100bcb.
//
// Solidity: function getClaim(bytes32 _claimId) view returns(uint256 topic, uint256 scheme, address issuer, bytes signature, bytes data, string uri)
func (_IClaimIssuer *IClaimIssuerCallerSession) GetClaim(_claimId [32]byte) (struct {
	Topic     *big.Int
	Scheme    *big.Int
	Issuer    common.Address
	Signature []byte
	Data      []byte
	Uri       string
}, error) {
	return _IClaimIssuer.Contract.GetClaim(&_IClaimIssuer.CallOpts, _claimId)
}

// GetClaimIdsByTopic is a free data retrieval call binding the contract method 0x80e9e9e1.
//
// Solidity: function getClaimIdsByTopic(uint256 _topic) view returns(bytes32[] claimIds)
func (_IClaimIssuer *IClaimIssuerCaller) GetClaimIdsByTopic(opts *bind.CallOpts, _topic *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "getClaimIdsByTopic", _topic)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetClaimIdsByTopic is a free data retrieval call binding the contract method 0x80e9e9e1.
//
// Solidity: function getClaimIdsByTopic(uint256 _topic) view returns(bytes32[] claimIds)
func (_IClaimIssuer *IClaimIssuerSession) GetClaimIdsByTopic(_topic *big.Int) ([][32]byte, error) {
	return _IClaimIssuer.Contract.GetClaimIdsByTopic(&_IClaimIssuer.CallOpts, _topic)
}

// GetClaimIdsByTopic is a free data retrieval call binding the contract method 0x80e9e9e1.
//
// Solidity: function getClaimIdsByTopic(uint256 _topic) view returns(bytes32[] claimIds)
func (_IClaimIssuer *IClaimIssuerCallerSession) GetClaimIdsByTopic(_topic *big.Int) ([][32]byte, error) {
	return _IClaimIssuer.Contract.GetClaimIdsByTopic(&_IClaimIssuer.CallOpts, _topic)
}

// GetKey is a free data retrieval call binding the contract method 0x12aaac70.
//
// Solidity: function getKey(bytes32 _key) view returns(uint256[] purposes, uint256 keyType, bytes32 key)
func (_IClaimIssuer *IClaimIssuerCaller) GetKey(opts *bind.CallOpts, _key [32]byte) (struct {
	Purposes []*big.Int
	KeyType  *big.Int
	Key      [32]byte
}, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "getKey", _key)

	outstruct := new(struct {
		Purposes []*big.Int
		KeyType  *big.Int
		Key      [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Purposes = *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	outstruct.KeyType = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Key = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// GetKey is a free data retrieval call binding the contract method 0x12aaac70.
//
// Solidity: function getKey(bytes32 _key) view returns(uint256[] purposes, uint256 keyType, bytes32 key)
func (_IClaimIssuer *IClaimIssuerSession) GetKey(_key [32]byte) (struct {
	Purposes []*big.Int
	KeyType  *big.Int
	Key      [32]byte
}, error) {
	return _IClaimIssuer.Contract.GetKey(&_IClaimIssuer.CallOpts, _key)
}

// GetKey is a free data retrieval call binding the contract method 0x12aaac70.
//
// Solidity: function getKey(bytes32 _key) view returns(uint256[] purposes, uint256 keyType, bytes32 key)
func (_IClaimIssuer *IClaimIssuerCallerSession) GetKey(_key [32]byte) (struct {
	Purposes []*big.Int
	KeyType  *big.Int
	Key      [32]byte
}, error) {
	return _IClaimIssuer.Contract.GetKey(&_IClaimIssuer.CallOpts, _key)
}

// GetKeyPurposes is a free data retrieval call binding the contract method 0xfb307b34.
//
// Solidity: function getKeyPurposes(bytes32 _key) view returns(uint256[] _purposes)
func (_IClaimIssuer *IClaimIssuerCaller) GetKeyPurposes(opts *bind.CallOpts, _key [32]byte) ([]*big.Int, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "getKeyPurposes", _key)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetKeyPurposes is a free data retrieval call binding the contract method 0xfb307b34.
//
// Solidity: function getKeyPurposes(bytes32 _key) view returns(uint256[] _purposes)
func (_IClaimIssuer *IClaimIssuerSession) GetKeyPurposes(_key [32]byte) ([]*big.Int, error) {
	return _IClaimIssuer.Contract.GetKeyPurposes(&_IClaimIssuer.CallOpts, _key)
}

// GetKeyPurposes is a free data retrieval call binding the contract method 0xfb307b34.
//
// Solidity: function getKeyPurposes(bytes32 _key) view returns(uint256[] _purposes)
func (_IClaimIssuer *IClaimIssuerCallerSession) GetKeyPurposes(_key [32]byte) ([]*big.Int, error) {
	return _IClaimIssuer.Contract.GetKeyPurposes(&_IClaimIssuer.CallOpts, _key)
}

// GetKeysByPurpose is a free data retrieval call binding the contract method 0x9010f726.
//
// Solidity: function getKeysByPurpose(uint256 _purpose) view returns(bytes32[] keys)
func (_IClaimIssuer *IClaimIssuerCaller) GetKeysByPurpose(opts *bind.CallOpts, _purpose *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "getKeysByPurpose", _purpose)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetKeysByPurpose is a free data retrieval call binding the contract method 0x9010f726.
//
// Solidity: function getKeysByPurpose(uint256 _purpose) view returns(bytes32[] keys)
func (_IClaimIssuer *IClaimIssuerSession) GetKeysByPurpose(_purpose *big.Int) ([][32]byte, error) {
	return _IClaimIssuer.Contract.GetKeysByPurpose(&_IClaimIssuer.CallOpts, _purpose)
}

// GetKeysByPurpose is a free data retrieval call binding the contract method 0x9010f726.
//
// Solidity: function getKeysByPurpose(uint256 _purpose) view returns(bytes32[] keys)
func (_IClaimIssuer *IClaimIssuerCallerSession) GetKeysByPurpose(_purpose *big.Int) ([][32]byte, error) {
	return _IClaimIssuer.Contract.GetKeysByPurpose(&_IClaimIssuer.CallOpts, _purpose)
}

// IsClaimRevoked is a free data retrieval call binding the contract method 0x2646b264.
//
// Solidity: function isClaimRevoked(bytes _sig) view returns(bool)
func (_IClaimIssuer *IClaimIssuerCaller) IsClaimRevoked(opts *bind.CallOpts, _sig []byte) (bool, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "isClaimRevoked", _sig)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsClaimRevoked is a free data retrieval call binding the contract method 0x2646b264.
//
// Solidity: function isClaimRevoked(bytes _sig) view returns(bool)
func (_IClaimIssuer *IClaimIssuerSession) IsClaimRevoked(_sig []byte) (bool, error) {
	return _IClaimIssuer.Contract.IsClaimRevoked(&_IClaimIssuer.CallOpts, _sig)
}

// IsClaimRevoked is a free data retrieval call binding the contract method 0x2646b264.
//
// Solidity: function isClaimRevoked(bytes _sig) view returns(bool)
func (_IClaimIssuer *IClaimIssuerCallerSession) IsClaimRevoked(_sig []byte) (bool, error) {
	return _IClaimIssuer.Contract.IsClaimRevoked(&_IClaimIssuer.CallOpts, _sig)
}

// IsClaimValid is a free data retrieval call binding the contract method 0xc0969a6e.
//
// Solidity: function isClaimValid(address _identity, uint256 claimTopic, bytes sig, bytes data) view returns(bool)
func (_IClaimIssuer *IClaimIssuerCaller) IsClaimValid(opts *bind.CallOpts, _identity common.Address, claimTopic *big.Int, sig []byte, data []byte) (bool, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "isClaimValid", _identity, claimTopic, sig, data)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsClaimValid is a free data retrieval call binding the contract method 0xc0969a6e.
//
// Solidity: function isClaimValid(address _identity, uint256 claimTopic, bytes sig, bytes data) view returns(bool)
func (_IClaimIssuer *IClaimIssuerSession) IsClaimValid(_identity common.Address, claimTopic *big.Int, sig []byte, data []byte) (bool, error) {
	return _IClaimIssuer.Contract.IsClaimValid(&_IClaimIssuer.CallOpts, _identity, claimTopic, sig, data)
}

// IsClaimValid is a free data retrieval call binding the contract method 0xc0969a6e.
//
// Solidity: function isClaimValid(address _identity, uint256 claimTopic, bytes sig, bytes data) view returns(bool)
func (_IClaimIssuer *IClaimIssuerCallerSession) IsClaimValid(_identity common.Address, claimTopic *big.Int, sig []byte, data []byte) (bool, error) {
	return _IClaimIssuer.Contract.IsClaimValid(&_IClaimIssuer.CallOpts, _identity, claimTopic, sig, data)
}

// KeyHasPurpose is a free data retrieval call binding the contract method 0xd202158d.
//
// Solidity: function keyHasPurpose(bytes32 _key, uint256 _purpose) view returns(bool exists)
func (_IClaimIssuer *IClaimIssuerCaller) KeyHasPurpose(opts *bind.CallOpts, _key [32]byte, _purpose *big.Int) (bool, error) {
	var out []interface{}
	err := _IClaimIssuer.contract.Call(opts, &out, "keyHasPurpose", _key, _purpose)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// KeyHasPurpose is a free data retrieval call binding the contract method 0xd202158d.
//
// Solidity: function keyHasPurpose(bytes32 _key, uint256 _purpose) view returns(bool exists)
func (_IClaimIssuer *IClaimIssuerSession) KeyHasPurpose(_key [32]byte, _purpose *big.Int) (bool, error) {
	return _IClaimIssuer.Contract.KeyHasPurpose(&_IClaimIssuer.CallOpts, _key, _purpose)
}

// KeyHasPurpose is a free data retrieval call binding the contract method 0xd202158d.
//
// Solidity: function keyHasPurpose(bytes32 _key, uint256 _purpose) view returns(bool exists)
func (_IClaimIssuer *IClaimIssuerCallerSession) KeyHasPurpose(_key [32]byte, _purpose *big.Int) (bool, error) {
	return _IClaimIssuer.Contract.KeyHasPurpose(&_IClaimIssuer.CallOpts, _key, _purpose)
}

// AddClaim is a paid mutator transaction binding the contract method 0xb1a34e0d.
//
// Solidity: function addClaim(uint256 _topic, uint256 _scheme, address issuer, bytes _signature, bytes _data, string _uri) returns(bytes32 claimRequestId)
func (_IClaimIssuer *IClaimIssuerTransactor) AddClaim(opts *bind.TransactOpts, _topic *big.Int, _scheme *big.Int, issuer common.Address, _signature []byte, _data []byte, _uri string) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "addClaim", _topic, _scheme, issuer, _signature, _data, _uri)
}

// AddClaim is a paid mutator transaction binding the contract method 0xb1a34e0d.
//
// Solidity: function addClaim(uint256 _topic, uint256 _scheme, address issuer, bytes _signature, bytes _data, string _uri) returns(bytes32 claimRequestId)
func (_IClaimIssuer *IClaimIssuerSession) AddClaim(_topic *big.Int, _scheme *big.Int, issuer common.Address, _signature []byte, _data []byte, _uri string) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.AddClaim(&_IClaimIssuer.TransactOpts, _topic, _scheme, issuer, _signature, _data, _uri)
}

// AddClaim is a paid mutator transaction binding the contract method 0xb1a34e0d.
//
// Solidity: function addClaim(uint256 _topic, uint256 _scheme, address issuer, bytes _signature, bytes _data, string _uri) returns(bytes32 claimRequestId)
func (_IClaimIssuer *IClaimIssuerTransactorSession) AddClaim(_topic *big.Int, _scheme *big.Int, issuer common.Address, _signature []byte, _data []byte, _uri string) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.AddClaim(&_IClaimIssuer.TransactOpts, _topic, _scheme, issuer, _signature, _data, _uri)
}

// AddKey is a paid mutator transaction binding the contract method 0x1d381240.
//
// Solidity: function addKey(bytes32 _key, uint256 _purpose, uint256 _keyType) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactor) AddKey(opts *bind.TransactOpts, _key [32]byte, _purpose *big.Int, _keyType *big.Int) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "addKey", _key, _purpose, _keyType)
}

// AddKey is a paid mutator transaction binding the contract method 0x1d381240.
//
// Solidity: function addKey(bytes32 _key, uint256 _purpose, uint256 _keyType) returns(bool success)
func (_IClaimIssuer *IClaimIssuerSession) AddKey(_key [32]byte, _purpose *big.Int, _keyType *big.Int) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.AddKey(&_IClaimIssuer.TransactOpts, _key, _purpose, _keyType)
}

// AddKey is a paid mutator transaction binding the contract method 0x1d381240.
//
// Solidity: function addKey(bytes32 _key, uint256 _purpose, uint256 _keyType) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactorSession) AddKey(_key [32]byte, _purpose *big.Int, _keyType *big.Int) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.AddKey(&_IClaimIssuer.TransactOpts, _key, _purpose, _keyType)
}

// Approve is a paid mutator transaction binding the contract method 0x747442d3.
//
// Solidity: function approve(uint256 _id, bool _approve) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactor) Approve(opts *bind.TransactOpts, _id *big.Int, _approve bool) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "approve", _id, _approve)
}

// Approve is a paid mutator transaction binding the contract method 0x747442d3.
//
// Solidity: function approve(uint256 _id, bool _approve) returns(bool success)
func (_IClaimIssuer *IClaimIssuerSession) Approve(_id *big.Int, _approve bool) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.Approve(&_IClaimIssuer.TransactOpts, _id, _approve)
}

// Approve is a paid mutator transaction binding the contract method 0x747442d3.
//
// Solidity: function approve(uint256 _id, bool _approve) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactorSession) Approve(_id *big.Int, _approve bool) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.Approve(&_IClaimIssuer.TransactOpts, _id, _approve)
}

// Execute is a paid mutator transaction binding the contract method 0xb61d27f6.
//
// Solidity: function execute(address _to, uint256 _value, bytes _data) payable returns(uint256 executionId)
func (_IClaimIssuer *IClaimIssuerTransactor) Execute(opts *bind.TransactOpts, _to common.Address, _value *big.Int, _data []byte) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "execute", _to, _value, _data)
}

// Execute is a paid mutator transaction binding the contract method 0xb61d27f6.
//
// Solidity: function execute(address _to, uint256 _value, bytes _data) payable returns(uint256 executionId)
func (_IClaimIssuer *IClaimIssuerSession) Execute(_to common.Address, _value *big.Int, _data []byte) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.Execute(&_IClaimIssuer.TransactOpts, _to, _value, _data)
}

// Execute is a paid mutator transaction binding the contract method 0xb61d27f6.
//
// Solidity: function execute(address _to, uint256 _value, bytes _data) payable returns(uint256 executionId)
func (_IClaimIssuer *IClaimIssuerTransactorSession) Execute(_to common.Address, _value *big.Int, _data []byte) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.Execute(&_IClaimIssuer.TransactOpts, _to, _value, _data)
}

// RemoveClaim is a paid mutator transaction binding the contract method 0x4eee424a.
//
// Solidity: function removeClaim(bytes32 _claimId) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactor) RemoveClaim(opts *bind.TransactOpts, _claimId [32]byte) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "removeClaim", _claimId)
}

// RemoveClaim is a paid mutator transaction binding the contract method 0x4eee424a.
//
// Solidity: function removeClaim(bytes32 _claimId) returns(bool success)
func (_IClaimIssuer *IClaimIssuerSession) RemoveClaim(_claimId [32]byte) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RemoveClaim(&_IClaimIssuer.TransactOpts, _claimId)
}

// RemoveClaim is a paid mutator transaction binding the contract method 0x4eee424a.
//
// Solidity: function removeClaim(bytes32 _claimId) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactorSession) RemoveClaim(_claimId [32]byte) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RemoveClaim(&_IClaimIssuer.TransactOpts, _claimId)
}

// RemoveKey is a paid mutator transaction binding the contract method 0x53d413c5.
//
// Solidity: function removeKey(bytes32 _key, uint256 _purpose) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactor) RemoveKey(opts *bind.TransactOpts, _key [32]byte, _purpose *big.Int) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "removeKey", _key, _purpose)
}

// RemoveKey is a paid mutator transaction binding the contract method 0x53d413c5.
//
// Solidity: function removeKey(bytes32 _key, uint256 _purpose) returns(bool success)
func (_IClaimIssuer *IClaimIssuerSession) RemoveKey(_key [32]byte, _purpose *big.Int) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RemoveKey(&_IClaimIssuer.TransactOpts, _key, _purpose)
}

// RemoveKey is a paid mutator transaction binding the contract method 0x53d413c5.
//
// Solidity: function removeKey(bytes32 _key, uint256 _purpose) returns(bool success)
func (_IClaimIssuer *IClaimIssuerTransactorSession) RemoveKey(_key [32]byte, _purpose *big.Int) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RemoveKey(&_IClaimIssuer.TransactOpts, _key, _purpose)
}

// RevokeClaim is a paid mutator transaction binding the contract method 0x73c33708.
//
// Solidity: function revokeClaim(bytes32 _claimId, address _identity) returns(bool)
func (_IClaimIssuer *IClaimIssuerTransactor) RevokeClaim(opts *bind.TransactOpts, _claimId [32]byte, _identity common.Address) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "revokeClaim", _claimId, _identity)
}

// RevokeClaim is a paid mutator transaction binding the contract method 0x73c33708.
//
// Solidity: function revokeClaim(bytes32 _claimId, address _identity) returns(bool)
func (_IClaimIssuer *IClaimIssuerSession) RevokeClaim(_claimId [32]byte, _identity common.Address) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RevokeClaim(&_IClaimIssuer.TransactOpts, _claimId, _identity)
}

// RevokeClaim is a paid mutator transaction binding the contract method 0x73c33708.
//
// Solidity: function revokeClaim(bytes32 _claimId, address _identity) returns(bool)
func (_IClaimIssuer *IClaimIssuerTransactorSession) RevokeClaim(_claimId [32]byte, _identity common.Address) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RevokeClaim(&_IClaimIssuer.TransactOpts, _claimId, _identity)
}

// RevokeClaimBySignature is a paid mutator transaction binding the contract method 0x9f7f9edd.
//
// Solidity: function revokeClaimBySignature(bytes signature) returns()
func (_IClaimIssuer *IClaimIssuerTransactor) RevokeClaimBySignature(opts *bind.TransactOpts, signature []byte) (*types.Transaction, error) {
	return _IClaimIssuer.contract.Transact(opts, "revokeClaimBySignature", signature)
}

// RevokeClaimBySignature is a paid mutator transaction binding the contract method 0x9f7f9edd.
//
// Solidity: function revokeClaimBySignature(bytes signature) returns()
func (_IClaimIssuer *IClaimIssuerSession) RevokeClaimBySignature(signature []byte) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RevokeClaimBySignature(&_IClaimIssuer.TransactOpts, signature)
}

// RevokeClaimBySignature is a paid mutator transaction binding the contract method 0x9f7f9edd.
//
// Solidity: function revokeClaimBySignature(bytes signature) returns()
func (_IClaimIssuer *IClaimIssuerTransactorSession) RevokeClaimBySignature(signature []byte) (*types.Transaction, error) {
	return _IClaimIssuer.Contract.RevokeClaimBySignature(&_IClaimIssuer.TransactOpts, signature)
}

// IClaimIssuerApprovedIterator is returned from FilterApproved and is used to iterate over the raw logs and unpacked data for Approved events raised by the IClaimIssuer contract.
type IClaimIssuerApprovedIterator struct {
	Event *IClaimIssuerApproved // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerApprovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerApproved)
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
		it.Event = new(IClaimIssuerApproved)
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
func (it *IClaimIssuerApprovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerApprovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerApproved represents a Approved event raised by the IClaimIssuer contract.
type IClaimIssuerApproved struct {
	ExecutionId *big.Int
	Approved    bool
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterApproved is a free log retrieval operation binding the contract event 0xb3932da477fe5d6c8ff2eafef050c0f3a1af18fc07121001482600f36f3715d8.
//
// Solidity: event Approved(uint256 indexed executionId, bool approved)
func (_IClaimIssuer *IClaimIssuerFilterer) FilterApproved(opts *bind.FilterOpts, executionId []*big.Int) (*IClaimIssuerApprovedIterator, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "Approved", executionIdRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerApprovedIterator{contract: _IClaimIssuer.contract, event: "Approved", logs: logs, sub: sub}, nil
}

// WatchApproved is a free log subscription operation binding the contract event 0xb3932da477fe5d6c8ff2eafef050c0f3a1af18fc07121001482600f36f3715d8.
//
// Solidity: event Approved(uint256 indexed executionId, bool approved)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchApproved(opts *bind.WatchOpts, sink chan<- *IClaimIssuerApproved, executionId []*big.Int) (event.Subscription, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "Approved", executionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerApproved)
				if err := _IClaimIssuer.contract.UnpackLog(event, "Approved", log); err != nil {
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

// ParseApproved is a log parse operation binding the contract event 0xb3932da477fe5d6c8ff2eafef050c0f3a1af18fc07121001482600f36f3715d8.
//
// Solidity: event Approved(uint256 indexed executionId, bool approved)
func (_IClaimIssuer *IClaimIssuerFilterer) ParseApproved(log types.Log) (*IClaimIssuerApproved, error) {
	event := new(IClaimIssuerApproved)
	if err := _IClaimIssuer.contract.UnpackLog(event, "Approved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerClaimAddedIterator is returned from FilterClaimAdded and is used to iterate over the raw logs and unpacked data for ClaimAdded events raised by the IClaimIssuer contract.
type IClaimIssuerClaimAddedIterator struct {
	Event *IClaimIssuerClaimAdded // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerClaimAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerClaimAdded)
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
		it.Event = new(IClaimIssuerClaimAdded)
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
func (it *IClaimIssuerClaimAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerClaimAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerClaimAdded represents a ClaimAdded event raised by the IClaimIssuer contract.
type IClaimIssuerClaimAdded struct {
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
func (_IClaimIssuer *IClaimIssuerFilterer) FilterClaimAdded(opts *bind.FilterOpts, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (*IClaimIssuerClaimAddedIterator, error) {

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

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "ClaimAdded", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerClaimAddedIterator{contract: _IClaimIssuer.contract, event: "ClaimAdded", logs: logs, sub: sub}, nil
}

// WatchClaimAdded is a free log subscription operation binding the contract event 0x46149b18aa084502c3f12bc75e19eda8bda8d102b82cce8474677a6d0d5f43c5.
//
// Solidity: event ClaimAdded(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchClaimAdded(opts *bind.WatchOpts, sink chan<- *IClaimIssuerClaimAdded, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "ClaimAdded", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerClaimAdded)
				if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimAdded", log); err != nil {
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
func (_IClaimIssuer *IClaimIssuerFilterer) ParseClaimAdded(log types.Log) (*IClaimIssuerClaimAdded, error) {
	event := new(IClaimIssuerClaimAdded)
	if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerClaimChangedIterator is returned from FilterClaimChanged and is used to iterate over the raw logs and unpacked data for ClaimChanged events raised by the IClaimIssuer contract.
type IClaimIssuerClaimChangedIterator struct {
	Event *IClaimIssuerClaimChanged // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerClaimChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerClaimChanged)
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
		it.Event = new(IClaimIssuerClaimChanged)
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
func (it *IClaimIssuerClaimChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerClaimChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerClaimChanged represents a ClaimChanged event raised by the IClaimIssuer contract.
type IClaimIssuerClaimChanged struct {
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
func (_IClaimIssuer *IClaimIssuerFilterer) FilterClaimChanged(opts *bind.FilterOpts, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (*IClaimIssuerClaimChangedIterator, error) {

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

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "ClaimChanged", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerClaimChangedIterator{contract: _IClaimIssuer.contract, event: "ClaimChanged", logs: logs, sub: sub}, nil
}

// WatchClaimChanged is a free log subscription operation binding the contract event 0x3bab293fc00db832d7619a9299914251b8747c036867ec056cbd506f60135b13.
//
// Solidity: event ClaimChanged(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchClaimChanged(opts *bind.WatchOpts, sink chan<- *IClaimIssuerClaimChanged, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "ClaimChanged", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerClaimChanged)
				if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimChanged", log); err != nil {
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
func (_IClaimIssuer *IClaimIssuerFilterer) ParseClaimChanged(log types.Log) (*IClaimIssuerClaimChanged, error) {
	event := new(IClaimIssuerClaimChanged)
	if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerClaimRemovedIterator is returned from FilterClaimRemoved and is used to iterate over the raw logs and unpacked data for ClaimRemoved events raised by the IClaimIssuer contract.
type IClaimIssuerClaimRemovedIterator struct {
	Event *IClaimIssuerClaimRemoved // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerClaimRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerClaimRemoved)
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
		it.Event = new(IClaimIssuerClaimRemoved)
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
func (it *IClaimIssuerClaimRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerClaimRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerClaimRemoved represents a ClaimRemoved event raised by the IClaimIssuer contract.
type IClaimIssuerClaimRemoved struct {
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
func (_IClaimIssuer *IClaimIssuerFilterer) FilterClaimRemoved(opts *bind.FilterOpts, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (*IClaimIssuerClaimRemovedIterator, error) {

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

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "ClaimRemoved", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerClaimRemovedIterator{contract: _IClaimIssuer.contract, event: "ClaimRemoved", logs: logs, sub: sub}, nil
}

// WatchClaimRemoved is a free log subscription operation binding the contract event 0x3cf57863a89432c61c4a27073c6ee39e8a764bff5a05aebfbcdcdc80b2e6130a.
//
// Solidity: event ClaimRemoved(bytes32 indexed claimId, uint256 indexed topic, uint256 scheme, address indexed issuer, bytes signature, bytes data, string uri)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchClaimRemoved(opts *bind.WatchOpts, sink chan<- *IClaimIssuerClaimRemoved, claimId [][32]byte, topic []*big.Int, issuer []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "ClaimRemoved", claimIdRule, topicRule, issuerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerClaimRemoved)
				if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimRemoved", log); err != nil {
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
func (_IClaimIssuer *IClaimIssuerFilterer) ParseClaimRemoved(log types.Log) (*IClaimIssuerClaimRemoved, error) {
	event := new(IClaimIssuerClaimRemoved)
	if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerClaimRevokedIterator is returned from FilterClaimRevoked and is used to iterate over the raw logs and unpacked data for ClaimRevoked events raised by the IClaimIssuer contract.
type IClaimIssuerClaimRevokedIterator struct {
	Event *IClaimIssuerClaimRevoked // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerClaimRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerClaimRevoked)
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
		it.Event = new(IClaimIssuerClaimRevoked)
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
func (it *IClaimIssuerClaimRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerClaimRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerClaimRevoked represents a ClaimRevoked event raised by the IClaimIssuer contract.
type IClaimIssuerClaimRevoked struct {
	Signature common.Hash
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterClaimRevoked is a free log retrieval operation binding the contract event 0x7f484e37f24c0a92f81dd74afa3027b3ea31f2e9fb6b9fa29fe9865f81ac5569.
//
// Solidity: event ClaimRevoked(bytes indexed signature)
func (_IClaimIssuer *IClaimIssuerFilterer) FilterClaimRevoked(opts *bind.FilterOpts, signature [][]byte) (*IClaimIssuerClaimRevokedIterator, error) {

	var signatureRule []interface{}
	for _, signatureItem := range signature {
		signatureRule = append(signatureRule, signatureItem)
	}

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "ClaimRevoked", signatureRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerClaimRevokedIterator{contract: _IClaimIssuer.contract, event: "ClaimRevoked", logs: logs, sub: sub}, nil
}

// WatchClaimRevoked is a free log subscription operation binding the contract event 0x7f484e37f24c0a92f81dd74afa3027b3ea31f2e9fb6b9fa29fe9865f81ac5569.
//
// Solidity: event ClaimRevoked(bytes indexed signature)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchClaimRevoked(opts *bind.WatchOpts, sink chan<- *IClaimIssuerClaimRevoked, signature [][]byte) (event.Subscription, error) {

	var signatureRule []interface{}
	for _, signatureItem := range signature {
		signatureRule = append(signatureRule, signatureItem)
	}

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "ClaimRevoked", signatureRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerClaimRevoked)
				if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimRevoked", log); err != nil {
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

// ParseClaimRevoked is a log parse operation binding the contract event 0x7f484e37f24c0a92f81dd74afa3027b3ea31f2e9fb6b9fa29fe9865f81ac5569.
//
// Solidity: event ClaimRevoked(bytes indexed signature)
func (_IClaimIssuer *IClaimIssuerFilterer) ParseClaimRevoked(log types.Log) (*IClaimIssuerClaimRevoked, error) {
	event := new(IClaimIssuerClaimRevoked)
	if err := _IClaimIssuer.contract.UnpackLog(event, "ClaimRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerExecutedIterator is returned from FilterExecuted and is used to iterate over the raw logs and unpacked data for Executed events raised by the IClaimIssuer contract.
type IClaimIssuerExecutedIterator struct {
	Event *IClaimIssuerExecuted // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerExecuted)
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
		it.Event = new(IClaimIssuerExecuted)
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
func (it *IClaimIssuerExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerExecuted represents a Executed event raised by the IClaimIssuer contract.
type IClaimIssuerExecuted struct {
	ExecutionId *big.Int
	To          common.Address
	Value       *big.Int
	Data        []byte
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterExecuted is a free log retrieval operation binding the contract event 0x1f920dbda597d7bf95035464170fa58d0a4b57f13a1c315ace6793b9f63688b8.
//
// Solidity: event Executed(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) FilterExecuted(opts *bind.FilterOpts, executionId []*big.Int, to []common.Address, value []*big.Int) (*IClaimIssuerExecutedIterator, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var valueRule []interface{}
	for _, valueItem := range value {
		valueRule = append(valueRule, valueItem)
	}

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "Executed", executionIdRule, toRule, valueRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerExecutedIterator{contract: _IClaimIssuer.contract, event: "Executed", logs: logs, sub: sub}, nil
}

// WatchExecuted is a free log subscription operation binding the contract event 0x1f920dbda597d7bf95035464170fa58d0a4b57f13a1c315ace6793b9f63688b8.
//
// Solidity: event Executed(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchExecuted(opts *bind.WatchOpts, sink chan<- *IClaimIssuerExecuted, executionId []*big.Int, to []common.Address, value []*big.Int) (event.Subscription, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var valueRule []interface{}
	for _, valueItem := range value {
		valueRule = append(valueRule, valueItem)
	}

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "Executed", executionIdRule, toRule, valueRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerExecuted)
				if err := _IClaimIssuer.contract.UnpackLog(event, "Executed", log); err != nil {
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

// ParseExecuted is a log parse operation binding the contract event 0x1f920dbda597d7bf95035464170fa58d0a4b57f13a1c315ace6793b9f63688b8.
//
// Solidity: event Executed(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) ParseExecuted(log types.Log) (*IClaimIssuerExecuted, error) {
	event := new(IClaimIssuerExecuted)
	if err := _IClaimIssuer.contract.UnpackLog(event, "Executed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerExecutionFailedIterator is returned from FilterExecutionFailed and is used to iterate over the raw logs and unpacked data for ExecutionFailed events raised by the IClaimIssuer contract.
type IClaimIssuerExecutionFailedIterator struct {
	Event *IClaimIssuerExecutionFailed // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerExecutionFailedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerExecutionFailed)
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
		it.Event = new(IClaimIssuerExecutionFailed)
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
func (it *IClaimIssuerExecutionFailedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerExecutionFailedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerExecutionFailed represents a ExecutionFailed event raised by the IClaimIssuer contract.
type IClaimIssuerExecutionFailed struct {
	ExecutionId *big.Int
	To          common.Address
	Value       *big.Int
	Data        []byte
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterExecutionFailed is a free log retrieval operation binding the contract event 0xe10c49d9f7c71da23262367013434763cfdb2332267641728d25cd712c5c6a68.
//
// Solidity: event ExecutionFailed(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) FilterExecutionFailed(opts *bind.FilterOpts, executionId []*big.Int, to []common.Address, value []*big.Int) (*IClaimIssuerExecutionFailedIterator, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var valueRule []interface{}
	for _, valueItem := range value {
		valueRule = append(valueRule, valueItem)
	}

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "ExecutionFailed", executionIdRule, toRule, valueRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerExecutionFailedIterator{contract: _IClaimIssuer.contract, event: "ExecutionFailed", logs: logs, sub: sub}, nil
}

// WatchExecutionFailed is a free log subscription operation binding the contract event 0xe10c49d9f7c71da23262367013434763cfdb2332267641728d25cd712c5c6a68.
//
// Solidity: event ExecutionFailed(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchExecutionFailed(opts *bind.WatchOpts, sink chan<- *IClaimIssuerExecutionFailed, executionId []*big.Int, to []common.Address, value []*big.Int) (event.Subscription, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var valueRule []interface{}
	for _, valueItem := range value {
		valueRule = append(valueRule, valueItem)
	}

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "ExecutionFailed", executionIdRule, toRule, valueRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerExecutionFailed)
				if err := _IClaimIssuer.contract.UnpackLog(event, "ExecutionFailed", log); err != nil {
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

// ParseExecutionFailed is a log parse operation binding the contract event 0xe10c49d9f7c71da23262367013434763cfdb2332267641728d25cd712c5c6a68.
//
// Solidity: event ExecutionFailed(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) ParseExecutionFailed(log types.Log) (*IClaimIssuerExecutionFailed, error) {
	event := new(IClaimIssuerExecutionFailed)
	if err := _IClaimIssuer.contract.UnpackLog(event, "ExecutionFailed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerExecutionRequestedIterator is returned from FilterExecutionRequested and is used to iterate over the raw logs and unpacked data for ExecutionRequested events raised by the IClaimIssuer contract.
type IClaimIssuerExecutionRequestedIterator struct {
	Event *IClaimIssuerExecutionRequested // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerExecutionRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerExecutionRequested)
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
		it.Event = new(IClaimIssuerExecutionRequested)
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
func (it *IClaimIssuerExecutionRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerExecutionRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerExecutionRequested represents a ExecutionRequested event raised by the IClaimIssuer contract.
type IClaimIssuerExecutionRequested struct {
	ExecutionId *big.Int
	To          common.Address
	Value       *big.Int
	Data        []byte
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterExecutionRequested is a free log retrieval operation binding the contract event 0x8afcfabcb00e47a53a8fc3e9f23ff47ee1926194bb1350dd007c50b412a6cee8.
//
// Solidity: event ExecutionRequested(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) FilterExecutionRequested(opts *bind.FilterOpts, executionId []*big.Int, to []common.Address, value []*big.Int) (*IClaimIssuerExecutionRequestedIterator, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var valueRule []interface{}
	for _, valueItem := range value {
		valueRule = append(valueRule, valueItem)
	}

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "ExecutionRequested", executionIdRule, toRule, valueRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerExecutionRequestedIterator{contract: _IClaimIssuer.contract, event: "ExecutionRequested", logs: logs, sub: sub}, nil
}

// WatchExecutionRequested is a free log subscription operation binding the contract event 0x8afcfabcb00e47a53a8fc3e9f23ff47ee1926194bb1350dd007c50b412a6cee8.
//
// Solidity: event ExecutionRequested(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchExecutionRequested(opts *bind.WatchOpts, sink chan<- *IClaimIssuerExecutionRequested, executionId []*big.Int, to []common.Address, value []*big.Int) (event.Subscription, error) {

	var executionIdRule []interface{}
	for _, executionIdItem := range executionId {
		executionIdRule = append(executionIdRule, executionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var valueRule []interface{}
	for _, valueItem := range value {
		valueRule = append(valueRule, valueItem)
	}

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "ExecutionRequested", executionIdRule, toRule, valueRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerExecutionRequested)
				if err := _IClaimIssuer.contract.UnpackLog(event, "ExecutionRequested", log); err != nil {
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

// ParseExecutionRequested is a log parse operation binding the contract event 0x8afcfabcb00e47a53a8fc3e9f23ff47ee1926194bb1350dd007c50b412a6cee8.
//
// Solidity: event ExecutionRequested(uint256 indexed executionId, address indexed to, uint256 indexed value, bytes data)
func (_IClaimIssuer *IClaimIssuerFilterer) ParseExecutionRequested(log types.Log) (*IClaimIssuerExecutionRequested, error) {
	event := new(IClaimIssuerExecutionRequested)
	if err := _IClaimIssuer.contract.UnpackLog(event, "ExecutionRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerKeyAddedIterator is returned from FilterKeyAdded and is used to iterate over the raw logs and unpacked data for KeyAdded events raised by the IClaimIssuer contract.
type IClaimIssuerKeyAddedIterator struct {
	Event *IClaimIssuerKeyAdded // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerKeyAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerKeyAdded)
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
		it.Event = new(IClaimIssuerKeyAdded)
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
func (it *IClaimIssuerKeyAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerKeyAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerKeyAdded represents a KeyAdded event raised by the IClaimIssuer contract.
type IClaimIssuerKeyAdded struct {
	Key     [32]byte
	Purpose *big.Int
	KeyType *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterKeyAdded is a free log retrieval operation binding the contract event 0x480000bb1edad8ca1470381cc334b1917fbd51c6531f3a623ea8e0ec7e38a6e9.
//
// Solidity: event KeyAdded(bytes32 indexed key, uint256 indexed purpose, uint256 indexed keyType)
func (_IClaimIssuer *IClaimIssuerFilterer) FilterKeyAdded(opts *bind.FilterOpts, key [][32]byte, purpose []*big.Int, keyType []*big.Int) (*IClaimIssuerKeyAddedIterator, error) {

	var keyRule []interface{}
	for _, keyItem := range key {
		keyRule = append(keyRule, keyItem)
	}
	var purposeRule []interface{}
	for _, purposeItem := range purpose {
		purposeRule = append(purposeRule, purposeItem)
	}
	var keyTypeRule []interface{}
	for _, keyTypeItem := range keyType {
		keyTypeRule = append(keyTypeRule, keyTypeItem)
	}

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "KeyAdded", keyRule, purposeRule, keyTypeRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerKeyAddedIterator{contract: _IClaimIssuer.contract, event: "KeyAdded", logs: logs, sub: sub}, nil
}

// WatchKeyAdded is a free log subscription operation binding the contract event 0x480000bb1edad8ca1470381cc334b1917fbd51c6531f3a623ea8e0ec7e38a6e9.
//
// Solidity: event KeyAdded(bytes32 indexed key, uint256 indexed purpose, uint256 indexed keyType)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchKeyAdded(opts *bind.WatchOpts, sink chan<- *IClaimIssuerKeyAdded, key [][32]byte, purpose []*big.Int, keyType []*big.Int) (event.Subscription, error) {

	var keyRule []interface{}
	for _, keyItem := range key {
		keyRule = append(keyRule, keyItem)
	}
	var purposeRule []interface{}
	for _, purposeItem := range purpose {
		purposeRule = append(purposeRule, purposeItem)
	}
	var keyTypeRule []interface{}
	for _, keyTypeItem := range keyType {
		keyTypeRule = append(keyTypeRule, keyTypeItem)
	}

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "KeyAdded", keyRule, purposeRule, keyTypeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerKeyAdded)
				if err := _IClaimIssuer.contract.UnpackLog(event, "KeyAdded", log); err != nil {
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

// ParseKeyAdded is a log parse operation binding the contract event 0x480000bb1edad8ca1470381cc334b1917fbd51c6531f3a623ea8e0ec7e38a6e9.
//
// Solidity: event KeyAdded(bytes32 indexed key, uint256 indexed purpose, uint256 indexed keyType)
func (_IClaimIssuer *IClaimIssuerFilterer) ParseKeyAdded(log types.Log) (*IClaimIssuerKeyAdded, error) {
	event := new(IClaimIssuerKeyAdded)
	if err := _IClaimIssuer.contract.UnpackLog(event, "KeyAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IClaimIssuerKeyRemovedIterator is returned from FilterKeyRemoved and is used to iterate over the raw logs and unpacked data for KeyRemoved events raised by the IClaimIssuer contract.
type IClaimIssuerKeyRemovedIterator struct {
	Event *IClaimIssuerKeyRemoved // Event containing the contract specifics and raw log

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
func (it *IClaimIssuerKeyRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IClaimIssuerKeyRemoved)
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
		it.Event = new(IClaimIssuerKeyRemoved)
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
func (it *IClaimIssuerKeyRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IClaimIssuerKeyRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IClaimIssuerKeyRemoved represents a KeyRemoved event raised by the IClaimIssuer contract.
type IClaimIssuerKeyRemoved struct {
	Key     [32]byte
	Purpose *big.Int
	KeyType *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterKeyRemoved is a free log retrieval operation binding the contract event 0x585a4aef50f8267a92b32412b331b20f7f8b96f2245b253b9cc50dcc621d3397.
//
// Solidity: event KeyRemoved(bytes32 indexed key, uint256 indexed purpose, uint256 indexed keyType)
func (_IClaimIssuer *IClaimIssuerFilterer) FilterKeyRemoved(opts *bind.FilterOpts, key [][32]byte, purpose []*big.Int, keyType []*big.Int) (*IClaimIssuerKeyRemovedIterator, error) {

	var keyRule []interface{}
	for _, keyItem := range key {
		keyRule = append(keyRule, keyItem)
	}
	var purposeRule []interface{}
	for _, purposeItem := range purpose {
		purposeRule = append(purposeRule, purposeItem)
	}
	var keyTypeRule []interface{}
	for _, keyTypeItem := range keyType {
		keyTypeRule = append(keyTypeRule, keyTypeItem)
	}

	logs, sub, err := _IClaimIssuer.contract.FilterLogs(opts, "KeyRemoved", keyRule, purposeRule, keyTypeRule)
	if err != nil {
		return nil, err
	}
	return &IClaimIssuerKeyRemovedIterator{contract: _IClaimIssuer.contract, event: "KeyRemoved", logs: logs, sub: sub}, nil
}

// WatchKeyRemoved is a free log subscription operation binding the contract event 0x585a4aef50f8267a92b32412b331b20f7f8b96f2245b253b9cc50dcc621d3397.
//
// Solidity: event KeyRemoved(bytes32 indexed key, uint256 indexed purpose, uint256 indexed keyType)
func (_IClaimIssuer *IClaimIssuerFilterer) WatchKeyRemoved(opts *bind.WatchOpts, sink chan<- *IClaimIssuerKeyRemoved, key [][32]byte, purpose []*big.Int, keyType []*big.Int) (event.Subscription, error) {

	var keyRule []interface{}
	for _, keyItem := range key {
		keyRule = append(keyRule, keyItem)
	}
	var purposeRule []interface{}
	for _, purposeItem := range purpose {
		purposeRule = append(purposeRule, purposeItem)
	}
	var keyTypeRule []interface{}
	for _, keyTypeItem := range keyType {
		keyTypeRule = append(keyTypeRule, keyTypeItem)
	}

	logs, sub, err := _IClaimIssuer.contract.WatchLogs(opts, "KeyRemoved", keyRule, purposeRule, keyTypeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IClaimIssuerKeyRemoved)
				if err := _IClaimIssuer.contract.UnpackLog(event, "KeyRemoved", log); err != nil {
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

// ParseKeyRemoved is a log parse operation binding the contract event 0x585a4aef50f8267a92b32412b331b20f7f8b96f2245b253b9cc50dcc621d3397.
//
// Solidity: event KeyRemoved(bytes32 indexed key, uint256 indexed purpose, uint256 indexed keyType)
func (_IClaimIssuer *IClaimIssuerFilterer) ParseKeyRemoved(log types.Log) (*IClaimIssuerKeyRemoved, error) {
	event := new(IClaimIssuerKeyRemoved)
	if err := _IClaimIssuer.contract.UnpackLog(event, "KeyRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
