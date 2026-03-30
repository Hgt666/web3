package models

import (
	"time"
)


type Auction struct {
	ID        uint    `json:"id" gorm:"primary_key"`
	Seller    string `json:"seller" gorm:"not null;size:255"`
	TokenId   uint `json:"tokenId" gorm:"not null;type:bigint;uniqueIndex"`
	StartPrice uint `json:"startPrice" gorm:"not null;type:bigint"`
	Duration  uint `json:"duration" gorm:"not null;type:bigint"`
	IsActive bool  `json:"isActive" gorm:"not null;"`
	HighestBidder string `json:"highestBidder" gorm:"not null;size:255"`
	HighestBid uint `json:"highestBid" gorm:"not null;type:bigint"`
	// EndTime time.Time `json:"endTime" gorm:"not null;"`
	CreatedAt time.Time `json:"createdAt" gorm:"not null;"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"not null;"`
	
}


type BigRecord struct {
	ID        uint    `json:"id" gorm:"primary_key"`
	AuctionId   uint `json:"tokenId" gorm:"not null;type:bigint"`
	Bidder    string `json:"bidder" gorm:"not null;size:255"`
	BidAmount uint `json:"amount" gorm:"not null;type:bigint"`
	CreatedAt time.Time `json:"createdAt" gorm:"not null;"`

}