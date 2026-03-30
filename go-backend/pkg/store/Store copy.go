// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package store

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

// PkgMetaData contains all meta data concerning the Pkg contract.
var PkgMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"get\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"increment\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"set\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// PkgABI is the input ABI used to generate the binding from.
// Deprecated: Use PkgMetaData.ABI instead.
var PkgABI = PkgMetaData.ABI

// Pkg is an auto generated Go binding around an Ethereum contract.
type Pkg struct {
	PkgCaller     // Read-only binding to the contract
	PkgTransactor // Write-only binding to the contract
	PkgFilterer   // Log filterer for contract events
}

// PkgCaller is an auto generated read-only Go binding around an Ethereum contract.
type PkgCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PkgTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PkgTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PkgFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PkgFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PkgSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PkgSession struct {
	Contract     *Pkg              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PkgCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PkgCallerSession struct {
	Contract *PkgCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// PkgTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PkgTransactorSession struct {
	Contract     *PkgTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PkgRaw is an auto generated low-level Go binding around an Ethereum contract.
type PkgRaw struct {
	Contract *Pkg // Generic contract binding to access the raw methods on
}

// PkgCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PkgCallerRaw struct {
	Contract *PkgCaller // Generic read-only contract binding to access the raw methods on
}

// PkgTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PkgTransactorRaw struct {
	Contract *PkgTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPkg creates a new instance of Pkg, bound to a specific deployed contract.
func NewPkg(address common.Address, backend bind.ContractBackend) (*Pkg, error) {
	contract, err := bindPkg(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Pkg{PkgCaller: PkgCaller{contract: contract}, PkgTransactor: PkgTransactor{contract: contract}, PkgFilterer: PkgFilterer{contract: contract}}, nil
}

// NewPkgCaller creates a new read-only instance of Pkg, bound to a specific deployed contract.
func NewPkgCaller(address common.Address, caller bind.ContractCaller) (*PkgCaller, error) {
	contract, err := bindPkg(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PkgCaller{contract: contract}, nil
}

// NewPkgTransactor creates a new write-only instance of Pkg, bound to a specific deployed contract.
func NewPkgTransactor(address common.Address, transactor bind.ContractTransactor) (*PkgTransactor, error) {
	contract, err := bindPkg(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PkgTransactor{contract: contract}, nil
}

// NewPkgFilterer creates a new log filterer instance of Pkg, bound to a specific deployed contract.
func NewPkgFilterer(address common.Address, filterer bind.ContractFilterer) (*PkgFilterer, error) {
	contract, err := bindPkg(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PkgFilterer{contract: contract}, nil
}

// bindPkg binds a generic wrapper to an already deployed contract.
func bindPkg(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PkgMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Pkg *PkgRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Pkg.Contract.PkgCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Pkg *PkgRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pkg.Contract.PkgTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Pkg *PkgRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Pkg.Contract.PkgTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Pkg *PkgCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Pkg.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Pkg *PkgTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pkg.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Pkg *PkgTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Pkg.Contract.contract.Transact(opts, method, params...)
}

// Get is a free data retrieval call binding the contract method 0x6d4ce63c.
//
// Solidity: function get() view returns(uint256)
func (_Pkg *PkgCaller) Get(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Pkg.contract.Call(opts, &out, "get")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Get is a free data retrieval call binding the contract method 0x6d4ce63c.
//
// Solidity: function get() view returns(uint256)
func (_Pkg *PkgSession) Get() (*big.Int, error) {
	return _Pkg.Contract.Get(&_Pkg.CallOpts)
}

// Get is a free data retrieval call binding the contract method 0x6d4ce63c.
//
// Solidity: function get() view returns(uint256)
func (_Pkg *PkgCallerSession) Get() (*big.Int, error) {
	return _Pkg.Contract.Get(&_Pkg.CallOpts)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Pkg *PkgTransactor) Increment(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pkg.contract.Transact(opts, "increment")
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Pkg *PkgSession) Increment() (*types.Transaction, error) {
	return _Pkg.Contract.Increment(&_Pkg.TransactOpts)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Pkg *PkgTransactorSession) Increment() (*types.Transaction, error) {
	return _Pkg.Contract.Increment(&_Pkg.TransactOpts)
}

// Set is a paid mutator transaction binding the contract method 0x60fe47b1.
//
// Solidity: function set(uint256 _value) returns()
func (_Pkg *PkgTransactor) Set(opts *bind.TransactOpts, _value *big.Int) (*types.Transaction, error) {
	return _Pkg.contract.Transact(opts, "set", _value)
}

// Set is a paid mutator transaction binding the contract method 0x60fe47b1.
//
// Solidity: function set(uint256 _value) returns()
func (_Pkg *PkgSession) Set(_value *big.Int) (*types.Transaction, error) {
	return _Pkg.Contract.Set(&_Pkg.TransactOpts, _value)
}

// Set is a paid mutator transaction binding the contract method 0x60fe47b1.
//
// Solidity: function set(uint256 _value) returns()
func (_Pkg *PkgTransactorSession) Set(_value *big.Int) (*types.Transaction, error) {
	return _Pkg.Contract.Set(&_Pkg.TransactOpts, _value)
}
