package sublogs

import (
	"context"
	"fmt"

	"github.com/demo1/config"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	// "github.com/ethereum/go-ethereum/event"

	"github.com/ethereum/go-ethereum/crypto"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/ethclient"
)

const MyNFTABI = `
[  {
	"type": "event",
	"name": "Mint",
	"inputs": [
	  {
		"name": "to",
		"type": "address",
		"indexed": true
	  },
	  {
		"name": "tokenId",
		"type": "uint256",
		"indexed": true
	  },
	  {
		"name": "tokenURI",
		"type": "string",
		"indexed": false

	  }
	]
  }
	]
`

const NFTMarketABI = `
[
	{
		"type": "event",
		"name": "AuctionCreated",
		"inputs": [
		  {
			"name": "auctionId",
			"type": "uint256",
			"indexed": true
		  },
		  {
			"name": "seller",
			"type": "address",
			"indexed": true
		  },
		  {
			"name": "tokenId",
			"type": "uint256",
			"indexed": true
		  },
		  {
			"name": "startingPrice",
			"type": "uint256",
			"indexed": false
		  },
		  {
			"name": "duration",
			"type": "uint256",
			"indexed": false
		  }
		]
	},
	{
		"type": "event",
		"name": "AuctionBid",
		"inputs": [
		  {
			"name": "auctionId",
			"type": "uint256",
			"indexed": true
		  },
		  {
			"name": "bidder",
			"type": "address",
			"indexed": true
		  },
		  {
			"name": "amount",
			"type": "uint256",
			"indexed": false
		  }
		]
	  },
	  {
		"type": "event",
		"name": "AuctionEnded",
		"inputs": [
		  {
			"name": "auctionId",
			"type": "uint256",
			"indexed": true
		  },
		  {
			"name": "winner",
			"type": "address",
			"indexed": true
		  },
		  {
			"name": "amount",
			"type": "uint256",
			"indexed": false
		  }
		]
	  }

]
`

// 实时监听MintNFT事件，并解析
func SubscribeMintNFT() {
	// 连接到区块链
	client, err := ethclient.Dial(config.GetConfig().WsURL)
	if err != nil {
		log.Fatal(err)
	}
	// 设置过滤器
	contractAddress := common.HexToAddress(config.GetConfig().NFTContractAddr)
	// 只过滤Mint事件，计算签名hash值
	eventSignatureHash := crypto.Keccak256Hash([]byte("Mint(address,uint256,string)"))
	// eventSignature := fmt.Sprintf("%v%v", "Mint(address,uint256,string)", contractAddress.Hex())
	// fmt.Println(eventSignature)
	// fmt.Printf("eventSignatureHash: %s\n", eventSignatureHash.Hex())

	query := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddress},
		Topics: [][]common.Hash{
			{eventSignatureHash},
		},
	}
	logs := make(chan types.Log)
	sub, err := client.SubscribeFilterLogs(context.Background(), query, logs)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("开始监听Mint事件...")

	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case vLog := <-logs:
			// fmt.Println("接收到事件日志:", vLog) // pointer to event log
			// 解析Mint事件
			contractAbi, err := abi.JSON(strings.NewReader(string(MyNFTABI)))
			if err != nil {
				log.Fatal(err)
			}
			// mintEvent :=contractAbi.Events["Mint"]
			// 匿名结构体
			mintData := struct {
				To       common.Address
				TokenId  *big.Int
				TokenURI string
			}{}
			// 解析事件数据
			err = contractAbi.UnpackIntoInterface(&mintData, "Mint", vLog.Data)
			if err != nil {
				log.Fatal(err)
			}
			// 从topics中获取indexed参数
			mintData.To = common.HexToAddress(vLog.Topics[1].Hex())
			mintData.TokenId = new(big.Int).SetBytes(vLog.Topics[2].Bytes())
			fmt.Printf("Mint Event - To: %s, TokenId: %s, TokenURI: %s\n", mintData.To.Hex(), mintData.TokenId.String(), mintData.TokenURI)

		}
	}

}

// 监听NFTMarket并解析事件
func SubscribeNFTMarket() {
	// 连接到区块链
	client, err := ethclient.Dial(config.GetConfig().WsURL)
	if err != nil {
		log.Fatal(err)
	}
	// 设置过滤器
	contractAddress := common.HexToAddress(config.GetConfig().NFTMarketContract)
	// 分别过滤CreateAuction、Bid、EndAuction事件，计算签名hash值
	createAuctionEventSignatureHash := crypto.Keccak256Hash([]byte("AuctionCreated(uint256,address,uint256,uint256,uint256)"))
	bidEventSignatureHash := crypto.Keccak256Hash([]byte("AuctionBid(uint256,address,uint256)"))
	endAuctionEventSignatureHash := crypto.Keccak256Hash([]byte("AuctionEnded(uint256,address,uint256)"))
	query := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddress},
		Topics: [][]common.Hash{
			{createAuctionEventSignatureHash, bidEventSignatureHash, endAuctionEventSignatureHash},
		},
	}
	logs := make(chan types.Log)
	sub, err := client.SubscribeFilterLogs(context.Background(), query, logs)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("开始监听NFTMarket事件...")

	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case vLog := <-logs:
			// fmt.Println("接收到事件日志:", vLog) // pointer to event log
			// 解析事件
			contractAbi, err := abi.JSON(strings.NewReader(string(NFTMarketABI)))
			if err != nil {
				log.Fatal(err)
			}
			switch vLog.Topics[0].Hex() {
			case createAuctionEventSignatureHash.Hex():
				fmt.Println("CreateAuction事件")
				// 匿名结构体
				auctionCreatedData := struct {
					AuctionId     *big.Int
					Seller        common.Address
					TokenId       *big.Int
					StartingPrice *big.Int
					Duration      *big.Int
				}{}
				// 解析事件数据
				err = contractAbi.UnpackIntoInterface(&auctionCreatedData,"AuctionCreated", vLog.Data)
				if err != nil {
					log.Fatal(err)
				}
				// 从topics中获取indexed参数
				if len(vLog.Topics) >= 4 {
					auctionCreatedData.AuctionId = new(big.Int).SetBytes(vLog.Topics[1].Bytes())
					auctionCreatedData.Seller = common.HexToAddress(vLog.Topics[2].Hex())
					auctionCreatedData.TokenId = new(big.Int).SetBytes(vLog.Topics[3].Bytes())
					fmt.Printf("AuctionCreated Event - AuctionId: %s, Seller: %s, TokenId: %s\n", 
					auctionCreatedData.AuctionId.String(), auctionCreatedData.Seller.Hex(), auctionCreatedData.TokenId.String())
				
				}
				// 解释非indexed参数
				fmt.Printf("StartingPrice: %s, Duration: %s\n", auctionCreatedData.StartingPrice.String(), auctionCreatedData.Duration.String())


			case bidEventSignatureHash.Hex():
				fmt.Println("Bid事件")
				// 匿名结构体
				bidData := struct{
					AuctionId *big.Int
					Bidder common.Address
					Amount *big.Int
				}{}
				// 解析事件数据
				err = contractAbi.UnpackIntoInterface(&bidData,"AuctionBid",vLog.Data)
				if err != nil {
					log.Fatal(err)
				}
				// 从topics中获取indexed参数
				if len(vLog.Topics) >= 3 {
					bidData.AuctionId = new(big.Int).SetBytes(vLog.Topics[1].Bytes())
					bidData.Bidder = common.HexToAddress(vLog.Topics[2].Hex())
					fmt.Printf("AuctionBid Event - AuctionId: %s, Bidder: %s\n", bidData.AuctionId.String(), bidData.Bidder.Hex())
				}
				// 解释非indexed参数
				fmt.Printf("Amount: %s\n", bidData.Amount.String())
			case endAuctionEventSignatureHash.Hex():
				fmt.Println("EndAuction事件")
				// 匿名结构体
				endAuctionData := struct{
					AuctionId *big.Int
					Winner common.Address
					Amount *big.Int
				}{}
				// 解析事件数据
				err =contractAbi.UnpackIntoInterface(&endAuctionData,"AuctionEnded",vLog.Data)
				if err != nil {
					log.Fatal(err)
				}
				// 从topics中获取indexed参数
				if len(vLog.Topics) >= 3 {
					endAuctionData.AuctionId = new(big.Int).SetBytes(vLog.Topics[1].Bytes())
					endAuctionData.Winner = common.HexToAddress(vLog.Topics[2].Hex())
					fmt.Printf("AuctionEnded Event - AuctionId: %s, Winner: %s\n", endAuctionData.AuctionId.String(), endAuctionData.Winner.Hex())
				}
				// 解释非indexed参数
				fmt.Printf("Amount: %s\n", endAuctionData.Amount.String())
				
			}
		}
	}
}
