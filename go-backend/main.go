package main

import (
	"fmt"

	"github.com/demo1/models"
	"github.com/demo1/router"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"github.com/demo1/sublogs"
)

func main() {
	r := router.SetupRouter()

	// 连接数据库
	dsn := "root:root123456@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("连接数据库失败：%v\n", err)
	}
	fmt.Println("连接数据库成功")

	// 迁移数据库
	db.AutoMigrate(&models.Auction{}, &models.BigRecord{})

	// 启动订阅
	go sublogs.SubscribeMintNFT()

	go sublogs.SubscribeNFTMarket()

	// go sublogs.SubscribeCreateAuction()

	// 解析事件日志
	// go sublogs.ParseEventLog()



	r.Run()

}
