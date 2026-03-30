package utils

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/demo1/pkg/nftMarket"
	"github.com/demo1/pkg/myNFT"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func ConnContract(_rpcURL string, _contractAddr string, _privateKey string) (*nftMarket.Nftmarket, error) {
	// 1. 连接链
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := ethclient.DialContext(ctx, _rpcURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// 2. 私钥（不带0x）
	privateKey, err := crypto.HexToECDSA(_privateKey)
	if err != nil {
		log.Fatal(err)
	}
	contractAddr := common.HexToAddress(_contractAddr)
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	fmt.Printf("fromeAddress:%v\n", fromAddress)

	// 3. 获取链ID
	chainId, err := client.ChainID(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("chainId:", chainId)

	// 创建实例
	instance, err := nftMarket.NewNftmarket(contractAddr, client)
	if err != nil {
		log.Fatal(err)
	}
	return instance, nil
}


func ConnMynftContract(_rpcURL string, _contractAddr string, _privateKey string) (*myNFT.Mynft, error) {
	// 1. 连接链
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := ethclient.DialContext(ctx, _rpcURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// 2. 私钥（不带0x）
	privateKey, err := crypto.HexToECDSA(_privateKey)
	if err != nil {
		log.Fatal(err)
	}
	contractAddr := common.HexToAddress(_contractAddr)
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	fmt.Printf("fromeAddress:%v\n", fromAddress)

	// 3. 获取链ID
	chainId, err := client.ChainID(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("chainId:", chainId)

	// 创建实例
	instance, err := myNFT.NewMynft(contractAddr, client)
	if err != nil {
		log.Fatal(err)
	}
	return instance, nil
}