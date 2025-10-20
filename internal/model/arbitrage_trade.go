package model

import "time"

// ArbitrageTrade 套利交易模型
type ArbitrageTrade struct {
	ID            uint                  `gorm:"primaryKey"`
	OpportunityID uint                  `gorm:"not null;index"`
	Opportunity   ArbitrageOpportunity  `gorm:"foreignKey:OpportunityID"`
	Exchange      string                `gorm:"type:varchar(20);not null;index"`
	OrderID       string                `gorm:"type:varchar(100)"`
	Side          string                `gorm:"type:varchar(10);not null"`
	Symbol        string                `gorm:"type:varchar(20);not null"`
	Price         float64               `gorm:"type:decimal(20,8);not null"`
	Quantity      float64               `gorm:"type:decimal(20,8);not null"`
	Fee           float64               `gorm:"type:decimal(20,8)"`
	Status        string                `gorm:"type:varchar(20);not null"`
	ExecutedAt    time.Time             `gorm:"default:now()"`
}

// TableName 指定資料表名稱
func (ArbitrageTrade) TableName() string {
	return "arbitrage_trades"
}

// IsBuy 檢查是否為買單
func (a *ArbitrageTrade) IsBuy() bool {
	return a.Side == "buy"
}

// IsSell 檢查是否為賣單
func (a *ArbitrageTrade) IsSell() bool {
	return a.Side == "sell"
}

