package model

import "time"

// TradingPair 交易對模型
type TradingPair struct {
	ID             uint      `gorm:"primaryKey"`
	Exchange       string    `gorm:"type:varchar(20);not null;index"`
	Symbol         string    `gorm:"type:varchar(20);not null;index"`
	BaseAsset      string    `gorm:"type:varchar(10);not null"`
	QuoteAsset     string    `gorm:"type:varchar(10);not null"`
	MinQuantity    float64   `gorm:"type:decimal(20,8)"`
	PricePrecision int       `gorm:"type:int"`
	CreatedAt      time.Time `gorm:"default:now()"`
}

// TableName 指定資料表名稱
func (TradingPair) TableName() string {
	return "trading_pairs"
}

