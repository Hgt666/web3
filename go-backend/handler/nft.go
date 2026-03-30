package handler

import (
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strconv"

	"github.com/demo1/config"
	"github.com/demo1/utils"
	"github.com/gin-gonic/gin"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	// "github.com/ethereum/go-ethereum/common"
)

// 查询已发行的NFT总数
func GetNfts(c *gin.Context) {
	rpcURL := config.GetConfig().RpcURL
	contractAddr := config.GetConfig().NFTContractAddr
	privateKeyHex := config.GetConfig().PrivateKeyHex

	instance, err := utils.ConnMynftContract(rpcURL, contractAddr, privateKeyHex)
	if err != nil {
		log.Fatal(err)
	}
	ops := &bind.CallOpts{}
	result, err := instance.TotalSupply(ops)
	if err != nil {
		log.Fatal(err)
		c.JSON(http.StatusOK,gin.H{
			"error":"无法连接到合约",
		})
		return
	}
	fmt.Printf("已发行的NFT总数:%d\n", result)

	c.JSON(http.StatusOK, gin.H{
		"totalSupply NFTs": result,
	})
}

// 查询某个地址拥有的NFT列表
func GetNftsByAddress(c *gin.Context) {
	tokenId := c.Query("tokenId")
	// fmt.Printf("当前地址:%s\n", addr)
	rpcURL := config.GetConfig().RpcURL
	contractAddr := config.GetConfig().NFTContractAddr
	privateKeyHex := config.GetConfig().PrivateKeyHex

	// 1. 连接链
	instance, err := utils.ConnMynftContract(rpcURL, contractAddr, privateKeyHex)
	if err != nil {
		log.Fatal(err)
		c.JSON(http.StatusOK,gin.H{
			"error":"无法连接到合约",
		})
	}
	ops := &bind.CallOpts{}
	// result, err := instance.BalanceOf(ops, common.BytesToAddress([]byte(addr)))
	// 将字符串转换为Int
	tokenIdInt, err := strconv.ParseInt(tokenId,10,64)
	if err != nil {
		log.Fatal(err)
	}
	result,err := instance.OwnerOf(ops,big.NewInt(tokenIdInt))
	if err != nil {
		log.Fatal(err)
		// 如果报错，说明该tokenId不存在
		c.JSON(http.StatusOK, gin.H{
			"NFT":    tokenId,
			"ownerOf": "该NFT不存在",
		})
		return
		
	}
	fmt.Printf("当前地址拥有的NFT列表:%d\n", result)
	c.JSON(http.StatusOK, gin.H{
		"NFT":    tokenId,
		"ownerOf": result,
	})
}
