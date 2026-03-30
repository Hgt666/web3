package handler

import (
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strconv"

	// "time"

	"github.com/demo1/config"
	// "github.com/demo1/models"
	"github.com/demo1/models"
	"github.com/demo1/utils"
	"github.com/gin-gonic/gin"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// 查询拍卖列表
func GetAuctions(c *gin.Context) {
	rpcURL := config.GetConfig().RpcURL
	contractAddr := config.GetConfig().NFTMarketContract
	privateKey := config.GetConfig().PrivateKeyHex
	// 1. 连接链
	instance, err := utils.ConnContract(rpcURL, contractAddr, privateKey)
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "连接链失败",
		})
		return
	}

	ops := &bind.CallOpts{}

	auctionCounter, err := instance.NextAuctionId(ops)
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "查询拍卖总数失败",
		})
		return
	}
	fmt.Println("auctionCounter:", auctionCounter)

	// 查找拍卖列表
	// 存储拍卖列表
	auctions := make([]models.Auction, 0)
	db := utils.ConnMysql()

	for i := 0; i < int(auctionCounter.Int64()); i++ {
		auctiondb := models.Auction{}
		// auction, err := instance.AuctionsList(ops, big.NewInt(int64(i)))
		auction, err := instance.Auctions(ops, big.NewInt(int64(i+1)))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "查询 Auctions列表失败",
			})
			return
		}
		auctiondb.ID = uint(i)
		auctiondb.Seller = auction.Seller.String()
		auctiondb.TokenId = uint(auction.TokenId.Int64())
		auctiondb.StartPrice = uint(auction.StartingPrice.Int64())
		auctiondb.Duration = uint(auction.Duration.Int64())
		auctiondb.IsActive = auction.IsActive
		auctiondb.HighestBidder = auction.HighestBidder.String()
		auctiondb.HighestBid = uint(auction.HighestBid.Int64())
		// auctiondb.EndTime = auctiondb.EndTime
		auctions = append(auctions, auctiondb)
	}
	// db.Create(&auctions)
	// db.Save(&auctions)
	// 写入数据库,如果记录已存在则更新
	for _, auction := range auctions {
		var existingAuction models.Auction
		result := db.Where("token_id = ?", auction.TokenId).First(&existingAuction)
		if result.Error != nil {
			// 记录不存在，创建新记录
			// fmt.Println("找不到记录，就新创建")
			db.Create(&auction)
		} else {
			// 记录存在，更新记录
			db.Model(&existingAuction).Updates(models.Auction{
				Seller:        auction.Seller,
				TokenId:       auction.TokenId,
				StartPrice:    auction.StartPrice,
				Duration:      auction.Duration,
				IsActive:      auction.IsActive,
				HighestBidder: auction.HighestBidder,
				HighestBid:    auction.HighestBid,
				// EndTime:       auction.EndTime,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"AuctionCounter": auctionCounter,
		"AuctionList":    auctions,
	})
}

// 出价记录
func BidRecords(c *gin.Context) {
	auctionId := c.Query("auctionId")
	fmt.Printf("auctionId:%s\n", auctionId)
	rpcURL := config.GetConfig().RpcURL
	contractAddr := config.GetConfig().NFTMarketContract
	privateKeyHex := config.GetConfig().PrivateKeyHex

	// 1. 连接链
	instance, err := utils.ConnContract(rpcURL, contractAddr, privateKeyHex)
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "连接链失败",
		})
		return
	}

	ops := &bind.CallOpts{}

	// 查询当前拍卖的出价记录
	// 将auctionId转换为big.Int类型
	auctionIdInt, err := strconv.ParseInt(auctionId, 10, 64)
	if err != nil {
		log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数不正确",
		})
		return
	}
	nextAuctionId, err := instance.NextAuctionId(ops)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("nextAuctionId:%d\n", nextAuctionId)

	// 写进数据库
	db := utils.ConnMysql()
	BidRecords := make([]models.BigRecord, 0)

	for i := 0; i < int(nextAuctionId.Int64()); i++ {
		var BidRecorddb models.BigRecord
		result, err := instance.BidRecordList(ops, big.NewInt(int64(auctionIdInt)), big.NewInt(int64(i)))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"error": "数据查询失败",
			})
			return
		}
		BidRecorddb.Bidder = result.Bidder.String()
		BidRecorddb.BidAmount = uint(result.Amount.Int64())
		BidRecorddb.AuctionId = uint(auctionIdInt)
		BidRecorddb.ID = uint(i)
		BidRecords = append(BidRecords, BidRecorddb)
		fmt.Printf("当前拍卖的出价记录:%v\n", result.Bidder.String())
		fmt.Printf("当前拍卖的出价金额:%d\n", result.Amount.Int64())
	}
	// db.Create(&BidRecords)
	// 写入数据库,如果记录已存在则更新
	for _, BigRecord := range BidRecords {
		var existingBidRecord models.BigRecord
		result := db.Where("auction_id = ? AND bidder = ?", BigRecord.AuctionId, BigRecord.Bidder).First(&existingBidRecord)
		// 同一个拍卖同一个出价人只保留一条记录，记录不存在则创建新记录
		if result.Error != nil {
			db.Create(&BigRecord)
		} else {
			db.Model(&existingBidRecord).Updates(models.BigRecord{
				AuctionId: BigRecord.AuctionId,
				Bidder:    BigRecord.Bidder,
				BidAmount: BigRecord.BidAmount,
			})
		}

	}
	// result, err := instance.BidRecordList(ops,big.NewInt(auctionIdInt), big.NewInt(int64(0)))
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "获取记录失败",
		})
		return
	}
	// fmt.Printf("当前拍卖的出价记录:%v\n", result.Bidder.String())
	// fmt.Printf("当前拍卖的出价金额:%d\n", result.Amount)
	c.JSON(http.StatusOK, gin.H{
		"auctionId": auctionIdInt,
		"result":    BidRecords,
	})
}

// 平台数据统计
func PlatformStat(c *gin.Context) {
	rpcURL := config.GetConfig().RpcURL
	contractAddr := config.GetConfig().NFTMarketContract
	privateKeyHex := config.GetConfig().PrivateKeyHex
	// 通过私钥获取账户地址
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "私钥错误",
		})
		return
	}
	// publickey := privateKey.Public()
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	fmt.Printf("fromAddress222:%v\n", fromAddress)
	// 1. 连接链
	instance, err := utils.ConnContract(rpcURL, contractAddr, privateKeyHex)
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "连接链失败",
		})
		return

	}
	ops := &bind.CallOpts{}
	// 拍卖总数
	totalAuctions, err := instance.NextAuctionId(ops)
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "获取拍卖总数失败",
		})
		return
	}
	fmt.Printf("拍卖总数：%d\n", totalAuctions)
	// 进行中、已结束的拍卖
	activeAuctionCount := 0
	endAuctionCount := 0

	for i := 0; i < int(totalAuctions.Int64()); i++ {
		auction, err := instance.Auctions(ops, big.NewInt(int64(i+1)))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"error": "查询拍卖列表失败",
			})
			return
		}
		if auction.IsActive {
			activeAuctionCount++
		} else {
			endAuctionCount++
		}
	}

	// 遍历拍卖列表，统计进行中和已结束的拍卖数量
	// for i := 0; i < int(totalAuctions.Int64()); i++ {
	// 	auction, err := instance.AuctionsList(ops, big.NewInt(int64(i)))
	// 	if err != nil {
	// 		// log.Fatal(err)
	// 		c.JSON(http.StatusBadRequest, gin.H{
	// 			"error": "查询拍卖列表失败",
	// 		})
	// 		return
	// 	}
	// 	if auction.IsActive {
	// 		fmt.Printf("进行中的 Auction:%v\n",auction.IsActive)
	// 		activeAuctionCount++
	// 	} else {
	// 		endAuctionCount++
	// 	}

	// }

	c.JSON(http.StatusOK, gin.H{
		"totalAuctions":  totalAuctions.Int64(),
		"activeAuctions": activeAuctionCount,
		"endAuctions":    endAuctionCount,
	})

}

// 某个地址拥有的NFTs
func AddressNFTs(c *gin.Context) {
	rpcURL := config.GetConfig().RpcURL
	contractAddr := config.GetConfig().NFTContractAddr
	privateKeyHex := config.GetConfig().PrivateKeyHex

	queryAddress := c.Query("address")
	fmt.Printf("queryAddress:%s\n", queryAddress)
	fmt.Println(000)
	instance, err := utils.ConnMynftContract(rpcURL, contractAddr, privateKeyHex)
	if err != nil {
		// log.Fatal(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "连接链失败",
		})
		return
	}
	ops := &bind.CallOpts{}

	result, err := instance.BalanceOf(ops, common.HexToAddress(queryAddress))
	balanceOf := make([]uint, 0)
	balanceOf = append(balanceOf, uint(result.Uint64()))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"error": "获取NFT数量失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"balanceOf": balanceOf,
	})

}
