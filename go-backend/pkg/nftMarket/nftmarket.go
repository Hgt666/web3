// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package nftMarket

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

// NFTMarketAuction is an auto generated low-level Go binding around an user-defined struct.
type NFTMarketAuction struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	// EndTime       *big.Int
}

// NftmarketMetaData contains all meta data concerning the Nftmarket contract.
var NftmarketMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_nftContract\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"fallback\",\"stateMutability\":\"payable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"auctions\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"seller\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"startingPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isActive\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"highestBidder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"highestBid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"endTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"auctionsList\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"seller\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"startingPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isActive\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"highestBidder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"highestBid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"endTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"bid\",\"inputs\":[{\"name\":\"_auctionId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"bidRecordList\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"bidder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"bidRecords\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"createAuction\",\"inputs\":[{\"name\":\"_tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_startingPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"endAuction\",\"inputs\":[{\"name\":\"_auctionId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getAuctions\",\"inputs\":[{\"name\":\"_auctionId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structNFTMarket.Auction\",\"components\":[{\"name\":\"seller\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"startingPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isActive\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"highestBidder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"highestBid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"endTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nextAuctionId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nftContract\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC721\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"onERC721Received\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingRefunds\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"userAuctions\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"seller\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"startingPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isActive\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"highestBidder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"highestBid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"endTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AuctionBid\",\"inputs\":[{\"name\":\"auctionId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"bidder\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"AuctionCreated\",\"inputs\":[{\"name\":\"auctionId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"seller\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"startingPrice\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"duration\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"AuctionEnded\",\"inputs\":[{\"name\":\"auctionId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"winner\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ReentrancyGuardReentrantCall\",\"inputs\":[]}]",
}

// NftmarketABI is the input ABI used to generate the binding from.
// Deprecated: Use NftmarketMetaData.ABI instead.
var NftmarketABI = NftmarketMetaData.ABI

// Nftmarket is an auto generated Go binding around an Ethereum contract.
type Nftmarket struct {
	NftmarketCaller     // Read-only binding to the contract
	NftmarketTransactor // Write-only binding to the contract
	NftmarketFilterer   // Log filterer for contract events
}

// NftmarketCaller is an auto generated read-only Go binding around an Ethereum contract.
type NftmarketCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NftmarketTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NftmarketTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NftmarketFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NftmarketFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NftmarketSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NftmarketSession struct {
	Contract     *Nftmarket        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NftmarketCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NftmarketCallerSession struct {
	Contract *NftmarketCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// NftmarketTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NftmarketTransactorSession struct {
	Contract     *NftmarketTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// NftmarketRaw is an auto generated low-level Go binding around an Ethereum contract.
type NftmarketRaw struct {
	Contract *Nftmarket // Generic contract binding to access the raw methods on
}

// NftmarketCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NftmarketCallerRaw struct {
	Contract *NftmarketCaller // Generic read-only contract binding to access the raw methods on
}

// NftmarketTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NftmarketTransactorRaw struct {
	Contract *NftmarketTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNftmarket creates a new instance of Nftmarket, bound to a specific deployed contract.
func NewNftmarket(address common.Address, backend bind.ContractBackend) (*Nftmarket, error) {
	contract, err := bindNftmarket(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Nftmarket{NftmarketCaller: NftmarketCaller{contract: contract}, NftmarketTransactor: NftmarketTransactor{contract: contract}, NftmarketFilterer: NftmarketFilterer{contract: contract}}, nil
}

// NewNftmarketCaller creates a new read-only instance of Nftmarket, bound to a specific deployed contract.
func NewNftmarketCaller(address common.Address, caller bind.ContractCaller) (*NftmarketCaller, error) {
	contract, err := bindNftmarket(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NftmarketCaller{contract: contract}, nil
}

// NewNftmarketTransactor creates a new write-only instance of Nftmarket, bound to a specific deployed contract.
func NewNftmarketTransactor(address common.Address, transactor bind.ContractTransactor) (*NftmarketTransactor, error) {
	contract, err := bindNftmarket(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NftmarketTransactor{contract: contract}, nil
}

// NewNftmarketFilterer creates a new log filterer instance of Nftmarket, bound to a specific deployed contract.
func NewNftmarketFilterer(address common.Address, filterer bind.ContractFilterer) (*NftmarketFilterer, error) {
	contract, err := bindNftmarket(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NftmarketFilterer{contract: contract}, nil
}

// bindNftmarket binds a generic wrapper to an already deployed contract.
func bindNftmarket(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NftmarketMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Nftmarket *NftmarketRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Nftmarket.Contract.NftmarketCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Nftmarket *NftmarketRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Nftmarket.Contract.NftmarketTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Nftmarket *NftmarketRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Nftmarket.Contract.NftmarketTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Nftmarket *NftmarketCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Nftmarket.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Nftmarket *NftmarketTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Nftmarket.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Nftmarket *NftmarketTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Nftmarket.Contract.contract.Transact(opts, method, params...)
}

// Auctions is a free data retrieval call binding the contract method 0x571a26a0.
//
// Solidity: function auctions(uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketCaller) Auctions(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "auctions", arg0)

	outstruct := new(struct {
		Seller        common.Address
		TokenId       *big.Int
		StartingPrice *big.Int
		Duration      *big.Int
		IsActive      bool
		HighestBidder common.Address
		HighestBid    *big.Int
		EndTime       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Seller = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.TokenId = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.StartingPrice = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Duration = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.IsActive = *abi.ConvertType(out[4], new(bool)).(*bool)
	outstruct.HighestBidder = *abi.ConvertType(out[5], new(common.Address)).(*common.Address)
	outstruct.HighestBid = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.EndTime = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Auctions is a free data retrieval call binding the contract method 0x571a26a0.
//
// Solidity: function auctions(uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketSession) Auctions(arg0 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	return _Nftmarket.Contract.Auctions(&_Nftmarket.CallOpts, arg0)
}

// Auctions is a free data retrieval call binding the contract method 0x571a26a0.
//
// Solidity: function auctions(uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketCallerSession) Auctions(arg0 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	return _Nftmarket.Contract.Auctions(&_Nftmarket.CallOpts, arg0)
}

// AuctionsList is a free data retrieval call binding the contract method 0xd02d67d0.
//
// Solidity: function auctionsList(uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketCaller) AuctionsList(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "auctionsList", arg0)

	outstruct := new(struct {
		Seller        common.Address
		TokenId       *big.Int
		StartingPrice *big.Int
		Duration      *big.Int
		IsActive      bool
		HighestBidder common.Address
		HighestBid    *big.Int
		EndTime       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Seller = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.TokenId = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.StartingPrice = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Duration = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.IsActive = *abi.ConvertType(out[4], new(bool)).(*bool)
	outstruct.HighestBidder = *abi.ConvertType(out[5], new(common.Address)).(*common.Address)
	outstruct.HighestBid = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.EndTime = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// AuctionsList is a free data retrieval call binding the contract method 0xd02d67d0.
//
// Solidity: function auctionsList(uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketSession) AuctionsList(arg0 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	return _Nftmarket.Contract.AuctionsList(&_Nftmarket.CallOpts, arg0)
}

// AuctionsList is a free data retrieval call binding the contract method 0xd02d67d0.
//
// Solidity: function auctionsList(uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketCallerSession) AuctionsList(arg0 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	return _Nftmarket.Contract.AuctionsList(&_Nftmarket.CallOpts, arg0)
}

// BidRecordList is a free data retrieval call binding the contract method 0x5b1796a7.
//
// Solidity: function bidRecordList(uint256 , uint256 ) view returns(address bidder, uint256 amount)
func (_Nftmarket *NftmarketCaller) BidRecordList(opts *bind.CallOpts, arg0 *big.Int, arg1 *big.Int) (struct {
	Bidder common.Address
	Amount *big.Int
}, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "bidRecordList", arg0, arg1)

	outstruct := new(struct {
		Bidder common.Address
		Amount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Bidder = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Amount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// BidRecordList is a free data retrieval call binding the contract method 0x5b1796a7.
//
// Solidity: function bidRecordList(uint256 , uint256 ) view returns(address bidder, uint256 amount)
func (_Nftmarket *NftmarketSession) BidRecordList(arg0 *big.Int, arg1 *big.Int) (struct {
	Bidder common.Address
	Amount *big.Int
}, error) {
	return _Nftmarket.Contract.BidRecordList(&_Nftmarket.CallOpts, arg0, arg1)
}

// BidRecordList is a free data retrieval call binding the contract method 0x5b1796a7.
//
// Solidity: function bidRecordList(uint256 , uint256 ) view returns(address bidder, uint256 amount)
func (_Nftmarket *NftmarketCallerSession) BidRecordList(arg0 *big.Int, arg1 *big.Int) (struct {
	Bidder common.Address
	Amount *big.Int
}, error) {
	return _Nftmarket.Contract.BidRecordList(&_Nftmarket.CallOpts, arg0, arg1)
}

// BidRecords is a free data retrieval call binding the contract method 0x6ce0572e.
//
// Solidity: function bidRecords(uint256 , address ) view returns(uint256)
func (_Nftmarket *NftmarketCaller) BidRecords(opts *bind.CallOpts, arg0 *big.Int, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "bidRecords", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BidRecords is a free data retrieval call binding the contract method 0x6ce0572e.
//
// Solidity: function bidRecords(uint256 , address ) view returns(uint256)
func (_Nftmarket *NftmarketSession) BidRecords(arg0 *big.Int, arg1 common.Address) (*big.Int, error) {
	return _Nftmarket.Contract.BidRecords(&_Nftmarket.CallOpts, arg0, arg1)
}

// BidRecords is a free data retrieval call binding the contract method 0x6ce0572e.
//
// Solidity: function bidRecords(uint256 , address ) view returns(uint256)
func (_Nftmarket *NftmarketCallerSession) BidRecords(arg0 *big.Int, arg1 common.Address) (*big.Int, error) {
	return _Nftmarket.Contract.BidRecords(&_Nftmarket.CallOpts, arg0, arg1)
}

// GetAuctions is a free data retrieval call binding the contract method 0x16be3d90.
//
// Solidity: function getAuctions(uint256 _auctionId) view returns((address,uint256,uint256,uint256,bool,address,uint256,uint256))
func (_Nftmarket *NftmarketCaller) GetAuctions(opts *bind.CallOpts, _auctionId *big.Int) (NFTMarketAuction, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "getAuctions", _auctionId)

	if err != nil {
		return *new(NFTMarketAuction), err
	}

	out0 := *abi.ConvertType(out[0], new(NFTMarketAuction)).(*NFTMarketAuction)

	return out0, err

}

// GetAuctions is a free data retrieval call binding the contract method 0x16be3d90.
//
// Solidity: function getAuctions(uint256 _auctionId) view returns((address,uint256,uint256,uint256,bool,address,uint256,uint256))
func (_Nftmarket *NftmarketSession) GetAuctions(_auctionId *big.Int) (NFTMarketAuction, error) {
	return _Nftmarket.Contract.GetAuctions(&_Nftmarket.CallOpts, _auctionId)
}

// GetAuctions is a free data retrieval call binding the contract method 0x16be3d90.
//
// Solidity: function getAuctions(uint256 _auctionId) view returns((address,uint256,uint256,uint256,bool,address,uint256,uint256))
func (_Nftmarket *NftmarketCallerSession) GetAuctions(_auctionId *big.Int) (NFTMarketAuction, error) {
	return _Nftmarket.Contract.GetAuctions(&_Nftmarket.CallOpts, _auctionId)
}

// NextAuctionId is a free data retrieval call binding the contract method 0xfc528482.
//
// Solidity: function nextAuctionId() view returns(uint256)
func (_Nftmarket *NftmarketCaller) NextAuctionId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "nextAuctionId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NextAuctionId is a free data retrieval call binding the contract method 0xfc528482.
//
// Solidity: function nextAuctionId() view returns(uint256)
func (_Nftmarket *NftmarketSession) NextAuctionId() (*big.Int, error) {
	return _Nftmarket.Contract.NextAuctionId(&_Nftmarket.CallOpts)
}

// NextAuctionId is a free data retrieval call binding the contract method 0xfc528482.
//
// Solidity: function nextAuctionId() view returns(uint256)
func (_Nftmarket *NftmarketCallerSession) NextAuctionId() (*big.Int, error) {
	return _Nftmarket.Contract.NextAuctionId(&_Nftmarket.CallOpts)
}

// NftContract is a free data retrieval call binding the contract method 0xd56d229d.
//
// Solidity: function nftContract() view returns(address)
func (_Nftmarket *NftmarketCaller) NftContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "nftContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NftContract is a free data retrieval call binding the contract method 0xd56d229d.
//
// Solidity: function nftContract() view returns(address)
func (_Nftmarket *NftmarketSession) NftContract() (common.Address, error) {
	return _Nftmarket.Contract.NftContract(&_Nftmarket.CallOpts)
}

// NftContract is a free data retrieval call binding the contract method 0xd56d229d.
//
// Solidity: function nftContract() view returns(address)
func (_Nftmarket *NftmarketCallerSession) NftContract() (common.Address, error) {
	return _Nftmarket.Contract.NftContract(&_Nftmarket.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Nftmarket *NftmarketCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Nftmarket *NftmarketSession) Owner() (common.Address, error) {
	return _Nftmarket.Contract.Owner(&_Nftmarket.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Nftmarket *NftmarketCallerSession) Owner() (common.Address, error) {
	return _Nftmarket.Contract.Owner(&_Nftmarket.CallOpts)
}

// PendingRefunds is a free data retrieval call binding the contract method 0xb613b114.
//
// Solidity: function pendingRefunds(address ) view returns(uint256)
func (_Nftmarket *NftmarketCaller) PendingRefunds(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "pendingRefunds", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingRefunds is a free data retrieval call binding the contract method 0xb613b114.
//
// Solidity: function pendingRefunds(address ) view returns(uint256)
func (_Nftmarket *NftmarketSession) PendingRefunds(arg0 common.Address) (*big.Int, error) {
	return _Nftmarket.Contract.PendingRefunds(&_Nftmarket.CallOpts, arg0)
}

// PendingRefunds is a free data retrieval call binding the contract method 0xb613b114.
//
// Solidity: function pendingRefunds(address ) view returns(uint256)
func (_Nftmarket *NftmarketCallerSession) PendingRefunds(arg0 common.Address) (*big.Int, error) {
	return _Nftmarket.Contract.PendingRefunds(&_Nftmarket.CallOpts, arg0)
}

// UserAuctions is a free data retrieval call binding the contract method 0xb4fbe80a.
//
// Solidity: function userAuctions(address , uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketCaller) UserAuctions(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	var out []interface{}
	err := _Nftmarket.contract.Call(opts, &out, "userAuctions", arg0, arg1)

	outstruct := new(struct {
		Seller        common.Address
		TokenId       *big.Int
		StartingPrice *big.Int
		Duration      *big.Int
		IsActive      bool
		HighestBidder common.Address
		HighestBid    *big.Int
		EndTime       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Seller = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.TokenId = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.StartingPrice = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Duration = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.IsActive = *abi.ConvertType(out[4], new(bool)).(*bool)
	outstruct.HighestBidder = *abi.ConvertType(out[5], new(common.Address)).(*common.Address)
	outstruct.HighestBid = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.EndTime = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// UserAuctions is a free data retrieval call binding the contract method 0xb4fbe80a.
//
// Solidity: function userAuctions(address , uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketSession) UserAuctions(arg0 common.Address, arg1 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	return _Nftmarket.Contract.UserAuctions(&_Nftmarket.CallOpts, arg0, arg1)
}

// UserAuctions is a free data retrieval call binding the contract method 0xb4fbe80a.
//
// Solidity: function userAuctions(address , uint256 ) view returns(address seller, uint256 tokenId, uint256 startingPrice, uint256 duration, bool isActive, address highestBidder, uint256 highestBid, uint256 endTime)
func (_Nftmarket *NftmarketCallerSession) UserAuctions(arg0 common.Address, arg1 *big.Int) (struct {
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	IsActive      bool
	HighestBidder common.Address
	HighestBid    *big.Int
	EndTime       *big.Int
}, error) {
	return _Nftmarket.Contract.UserAuctions(&_Nftmarket.CallOpts, arg0, arg1)
}

// Bid is a paid mutator transaction binding the contract method 0x454a2ab3.
//
// Solidity: function bid(uint256 _auctionId) payable returns()
func (_Nftmarket *NftmarketTransactor) Bid(opts *bind.TransactOpts, _auctionId *big.Int) (*types.Transaction, error) {
	return _Nftmarket.contract.Transact(opts, "bid", _auctionId)
}

// Bid is a paid mutator transaction binding the contract method 0x454a2ab3.
//
// Solidity: function bid(uint256 _auctionId) payable returns()
func (_Nftmarket *NftmarketSession) Bid(_auctionId *big.Int) (*types.Transaction, error) {
	return _Nftmarket.Contract.Bid(&_Nftmarket.TransactOpts, _auctionId)
}

// Bid is a paid mutator transaction binding the contract method 0x454a2ab3.
//
// Solidity: function bid(uint256 _auctionId) payable returns()
func (_Nftmarket *NftmarketTransactorSession) Bid(_auctionId *big.Int) (*types.Transaction, error) {
	return _Nftmarket.Contract.Bid(&_Nftmarket.TransactOpts, _auctionId)
}

// CreateAuction is a paid mutator transaction binding the contract method 0xcda4beef.
//
// Solidity: function createAuction(uint256 _tokenId, uint256 _startingPrice, uint256 _duration) returns(uint256)
func (_Nftmarket *NftmarketTransactor) CreateAuction(opts *bind.TransactOpts, _tokenId *big.Int, _startingPrice *big.Int, _duration *big.Int) (*types.Transaction, error) {
	return _Nftmarket.contract.Transact(opts, "createAuction", _tokenId, _startingPrice, _duration)
}

// CreateAuction is a paid mutator transaction binding the contract method 0xcda4beef.
//
// Solidity: function createAuction(uint256 _tokenId, uint256 _startingPrice, uint256 _duration) returns(uint256)
func (_Nftmarket *NftmarketSession) CreateAuction(_tokenId *big.Int, _startingPrice *big.Int, _duration *big.Int) (*types.Transaction, error) {
	return _Nftmarket.Contract.CreateAuction(&_Nftmarket.TransactOpts, _tokenId, _startingPrice, _duration)
}

// CreateAuction is a paid mutator transaction binding the contract method 0xcda4beef.
//
// Solidity: function createAuction(uint256 _tokenId, uint256 _startingPrice, uint256 _duration) returns(uint256)
func (_Nftmarket *NftmarketTransactorSession) CreateAuction(_tokenId *big.Int, _startingPrice *big.Int, _duration *big.Int) (*types.Transaction, error) {
	return _Nftmarket.Contract.CreateAuction(&_Nftmarket.TransactOpts, _tokenId, _startingPrice, _duration)
}

// EndAuction is a paid mutator transaction binding the contract method 0xb9a2de3a.
//
// Solidity: function endAuction(uint256 _auctionId) returns()
func (_Nftmarket *NftmarketTransactor) EndAuction(opts *bind.TransactOpts, _auctionId *big.Int) (*types.Transaction, error) {
	return _Nftmarket.contract.Transact(opts, "endAuction", _auctionId)
}

// EndAuction is a paid mutator transaction binding the contract method 0xb9a2de3a.
//
// Solidity: function endAuction(uint256 _auctionId) returns()
func (_Nftmarket *NftmarketSession) EndAuction(_auctionId *big.Int) (*types.Transaction, error) {
	return _Nftmarket.Contract.EndAuction(&_Nftmarket.TransactOpts, _auctionId)
}

// EndAuction is a paid mutator transaction binding the contract method 0xb9a2de3a.
//
// Solidity: function endAuction(uint256 _auctionId) returns()
func (_Nftmarket *NftmarketTransactorSession) EndAuction(_auctionId *big.Int) (*types.Transaction, error) {
	return _Nftmarket.Contract.EndAuction(&_Nftmarket.TransactOpts, _auctionId)
}

// OnERC721Received is a paid mutator transaction binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 , bytes ) returns(bytes4)
func (_Nftmarket *NftmarketTransactor) OnERC721Received(opts *bind.TransactOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 []byte) (*types.Transaction, error) {
	return _Nftmarket.contract.Transact(opts, "onERC721Received", arg0, arg1, arg2, arg3)
}

// OnERC721Received is a paid mutator transaction binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 , bytes ) returns(bytes4)
func (_Nftmarket *NftmarketSession) OnERC721Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 []byte) (*types.Transaction, error) {
	return _Nftmarket.Contract.OnERC721Received(&_Nftmarket.TransactOpts, arg0, arg1, arg2, arg3)
}

// OnERC721Received is a paid mutator transaction binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 , bytes ) returns(bytes4)
func (_Nftmarket *NftmarketTransactorSession) OnERC721Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 []byte) (*types.Transaction, error) {
	return _Nftmarket.Contract.OnERC721Received(&_Nftmarket.TransactOpts, arg0, arg1, arg2, arg3)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Nftmarket *NftmarketTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Nftmarket.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Nftmarket *NftmarketSession) RenounceOwnership() (*types.Transaction, error) {
	return _Nftmarket.Contract.RenounceOwnership(&_Nftmarket.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Nftmarket *NftmarketTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _Nftmarket.Contract.RenounceOwnership(&_Nftmarket.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Nftmarket *NftmarketTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Nftmarket.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Nftmarket *NftmarketSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Nftmarket.Contract.TransferOwnership(&_Nftmarket.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Nftmarket *NftmarketTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Nftmarket.Contract.TransferOwnership(&_Nftmarket.TransactOpts, newOwner)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Nftmarket *NftmarketTransactor) Withdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Nftmarket.contract.Transact(opts, "withdraw")
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Nftmarket *NftmarketSession) Withdraw() (*types.Transaction, error) {
	return _Nftmarket.Contract.Withdraw(&_Nftmarket.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Nftmarket *NftmarketTransactorSession) Withdraw() (*types.Transaction, error) {
	return _Nftmarket.Contract.Withdraw(&_Nftmarket.TransactOpts)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_Nftmarket *NftmarketTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _Nftmarket.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_Nftmarket *NftmarketSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _Nftmarket.Contract.Fallback(&_Nftmarket.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_Nftmarket *NftmarketTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _Nftmarket.Contract.Fallback(&_Nftmarket.TransactOpts, calldata)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Nftmarket *NftmarketTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Nftmarket.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Nftmarket *NftmarketSession) Receive() (*types.Transaction, error) {
	return _Nftmarket.Contract.Receive(&_Nftmarket.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Nftmarket *NftmarketTransactorSession) Receive() (*types.Transaction, error) {
	return _Nftmarket.Contract.Receive(&_Nftmarket.TransactOpts)
}

// NftmarketAuctionBidIterator is returned from FilterAuctionBid and is used to iterate over the raw logs and unpacked data for AuctionBid events raised by the Nftmarket contract.
type NftmarketAuctionBidIterator struct {
	Event *NftmarketAuctionBid // Event containing the contract specifics and raw log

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
func (it *NftmarketAuctionBidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NftmarketAuctionBid)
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
		it.Event = new(NftmarketAuctionBid)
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
func (it *NftmarketAuctionBidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NftmarketAuctionBidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NftmarketAuctionBid represents a AuctionBid event raised by the Nftmarket contract.
type NftmarketAuctionBid struct {
	AuctionId *big.Int
	Bidder    common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAuctionBid is a free log retrieval operation binding the contract event 0xb8d756f2d1da4663767eb4d559780ace84f2f65a421a60ddcb47e8b2e5d2fd26.
//
// Solidity: event AuctionBid(uint256 auctionId, address bidder, uint256 amount)
func (_Nftmarket *NftmarketFilterer) FilterAuctionBid(opts *bind.FilterOpts) (*NftmarketAuctionBidIterator, error) {

	logs, sub, err := _Nftmarket.contract.FilterLogs(opts, "AuctionBid")
	if err != nil {
		return nil, err
	}
	return &NftmarketAuctionBidIterator{contract: _Nftmarket.contract, event: "AuctionBid", logs: logs, sub: sub}, nil
}

// WatchAuctionBid is a free log subscription operation binding the contract event 0xb8d756f2d1da4663767eb4d559780ace84f2f65a421a60ddcb47e8b2e5d2fd26.
//
// Solidity: event AuctionBid(uint256 auctionId, address bidder, uint256 amount)
func (_Nftmarket *NftmarketFilterer) WatchAuctionBid(opts *bind.WatchOpts, sink chan<- *NftmarketAuctionBid) (event.Subscription, error) {

	logs, sub, err := _Nftmarket.contract.WatchLogs(opts, "AuctionBid")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NftmarketAuctionBid)
				if err := _Nftmarket.contract.UnpackLog(event, "AuctionBid", log); err != nil {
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

// ParseAuctionBid is a log parse operation binding the contract event 0xb8d756f2d1da4663767eb4d559780ace84f2f65a421a60ddcb47e8b2e5d2fd26.
//
// Solidity: event AuctionBid(uint256 auctionId, address bidder, uint256 amount)
func (_Nftmarket *NftmarketFilterer) ParseAuctionBid(log types.Log) (*NftmarketAuctionBid, error) {
	event := new(NftmarketAuctionBid)
	if err := _Nftmarket.contract.UnpackLog(event, "AuctionBid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NftmarketAuctionCreatedIterator is returned from FilterAuctionCreated and is used to iterate over the raw logs and unpacked data for AuctionCreated events raised by the Nftmarket contract.
type NftmarketAuctionCreatedIterator struct {
	Event *NftmarketAuctionCreated // Event containing the contract specifics and raw log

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
func (it *NftmarketAuctionCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NftmarketAuctionCreated)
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
		it.Event = new(NftmarketAuctionCreated)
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
func (it *NftmarketAuctionCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NftmarketAuctionCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NftmarketAuctionCreated represents a AuctionCreated event raised by the Nftmarket contract.
type NftmarketAuctionCreated struct {
	AuctionId     *big.Int
	Seller        common.Address
	TokenId       *big.Int
	StartingPrice *big.Int
	Duration      *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAuctionCreated is a free log retrieval operation binding the contract event 0x05f9bf100dd0ca9f37f08e0526690286d357ed7d6c5a4ac29730440b6e2dfd62.
//
// Solidity: event AuctionCreated(uint256 auctionId, address seller, uint256 tokenId, uint256 startingPrice, uint256 duration)
func (_Nftmarket *NftmarketFilterer) FilterAuctionCreated(opts *bind.FilterOpts) (*NftmarketAuctionCreatedIterator, error) {

	logs, sub, err := _Nftmarket.contract.FilterLogs(opts, "AuctionCreated")
	if err != nil {
		return nil, err
	}
	return &NftmarketAuctionCreatedIterator{contract: _Nftmarket.contract, event: "AuctionCreated", logs: logs, sub: sub}, nil
}

// WatchAuctionCreated is a free log subscription operation binding the contract event 0x05f9bf100dd0ca9f37f08e0526690286d357ed7d6c5a4ac29730440b6e2dfd62.
//
// Solidity: event AuctionCreated(uint256 auctionId, address seller, uint256 tokenId, uint256 startingPrice, uint256 duration)
func (_Nftmarket *NftmarketFilterer) WatchAuctionCreated(opts *bind.WatchOpts, sink chan<- *NftmarketAuctionCreated) (event.Subscription, error) {

	logs, sub, err := _Nftmarket.contract.WatchLogs(opts, "AuctionCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NftmarketAuctionCreated)
				if err := _Nftmarket.contract.UnpackLog(event, "AuctionCreated", log); err != nil {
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

// ParseAuctionCreated is a log parse operation binding the contract event 0x05f9bf100dd0ca9f37f08e0526690286d357ed7d6c5a4ac29730440b6e2dfd62.
//
// Solidity: event AuctionCreated(uint256 auctionId, address seller, uint256 tokenId, uint256 startingPrice, uint256 duration)
func (_Nftmarket *NftmarketFilterer) ParseAuctionCreated(log types.Log) (*NftmarketAuctionCreated, error) {
	event := new(NftmarketAuctionCreated)
	if err := _Nftmarket.contract.UnpackLog(event, "AuctionCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NftmarketAuctionEndedIterator is returned from FilterAuctionEnded and is used to iterate over the raw logs and unpacked data for AuctionEnded events raised by the Nftmarket contract.
type NftmarketAuctionEndedIterator struct {
	Event *NftmarketAuctionEnded // Event containing the contract specifics and raw log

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
func (it *NftmarketAuctionEndedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NftmarketAuctionEnded)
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
		it.Event = new(NftmarketAuctionEnded)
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
func (it *NftmarketAuctionEndedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NftmarketAuctionEndedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NftmarketAuctionEnded represents a AuctionEnded event raised by the Nftmarket contract.
type NftmarketAuctionEnded struct {
	AuctionId *big.Int
	Winner    common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAuctionEnded is a free log retrieval operation binding the contract event 0xd2aa34a4fdbbc6dff6a3e56f46e0f3ae2a31d7785ff3487aa5c95c642acea501.
//
// Solidity: event AuctionEnded(uint256 auctionId, address winner, uint256 amount)
func (_Nftmarket *NftmarketFilterer) FilterAuctionEnded(opts *bind.FilterOpts) (*NftmarketAuctionEndedIterator, error) {

	logs, sub, err := _Nftmarket.contract.FilterLogs(opts, "AuctionEnded")
	if err != nil {
		return nil, err
	}
	return &NftmarketAuctionEndedIterator{contract: _Nftmarket.contract, event: "AuctionEnded", logs: logs, sub: sub}, nil
}

// WatchAuctionEnded is a free log subscription operation binding the contract event 0xd2aa34a4fdbbc6dff6a3e56f46e0f3ae2a31d7785ff3487aa5c95c642acea501.
//
// Solidity: event AuctionEnded(uint256 auctionId, address winner, uint256 amount)
func (_Nftmarket *NftmarketFilterer) WatchAuctionEnded(opts *bind.WatchOpts, sink chan<- *NftmarketAuctionEnded) (event.Subscription, error) {

	logs, sub, err := _Nftmarket.contract.WatchLogs(opts, "AuctionEnded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NftmarketAuctionEnded)
				if err := _Nftmarket.contract.UnpackLog(event, "AuctionEnded", log); err != nil {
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

// ParseAuctionEnded is a log parse operation binding the contract event 0xd2aa34a4fdbbc6dff6a3e56f46e0f3ae2a31d7785ff3487aa5c95c642acea501.
//
// Solidity: event AuctionEnded(uint256 auctionId, address winner, uint256 amount)
func (_Nftmarket *NftmarketFilterer) ParseAuctionEnded(log types.Log) (*NftmarketAuctionEnded, error) {
	event := new(NftmarketAuctionEnded)
	if err := _Nftmarket.contract.UnpackLog(event, "AuctionEnded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NftmarketOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Nftmarket contract.
type NftmarketOwnershipTransferredIterator struct {
	Event *NftmarketOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *NftmarketOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NftmarketOwnershipTransferred)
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
		it.Event = new(NftmarketOwnershipTransferred)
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
func (it *NftmarketOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NftmarketOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NftmarketOwnershipTransferred represents a OwnershipTransferred event raised by the Nftmarket contract.
type NftmarketOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Nftmarket *NftmarketFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*NftmarketOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Nftmarket.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &NftmarketOwnershipTransferredIterator{contract: _Nftmarket.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Nftmarket *NftmarketFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *NftmarketOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Nftmarket.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NftmarketOwnershipTransferred)
				if err := _Nftmarket.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Nftmarket *NftmarketFilterer) ParseOwnershipTransferred(log types.Log) (*NftmarketOwnershipTransferred, error) {
	event := new(NftmarketOwnershipTransferred)
	if err := _Nftmarket.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
