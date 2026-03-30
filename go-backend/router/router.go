package router

import (
	"github.com/gin-gonic/gin"
	"github.com/demo1/handler"
)

// 注册router
func SetupRouter() *gin.Engine {
	r := gin.Default()
	// 注册路由
	r.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "hello world",
		})
	})

	api := r.Group("/api")
	{
		api.GET("/GetAuctions", handler.GetAuctions)
		api.GET("/BidRecords",handler.BidRecords)
		api.GET("/PlatformStat",handler.PlatformStat)
		api.GET("/GetNftsByAddress",handler.GetNftsByAddress)
		api.GET("/GetNfts",handler.GetNfts)
		api.GET("/AddressNFTs",handler.AddressNFTs)
	}

	return r
}
