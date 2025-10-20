package model

import "time"

// ArbitrageOpportunity 套利機會模型
type ArbitrageOpportunity struct {
	ID               uint      `gorm:"primaryKey"`
	Type             string    `gorm:"type:varchar(20);not null"`
	ExchangeA        string    `gorm:"type:varchar(20);not null"`
	ExchangeB        string    `gorm:"type:varchar(20)"`
	Symbol           string    `gorm:"type:varchar(20);not null"`
	PriceA           float64   `gorm:"type:decimal(20,8);not null"`
	PriceB           float64   `gorm:"type:decimal(20,8)"`
	SpreadPercentage float64   `gorm:"type:decimal(10,4);not null"`
	ExpectedProfit   float64   `gorm:"type:decimal(20,8)"`
	Status           string    `gorm:"type:varchar(20);default:'identified';index"`
	CreatedAt        time.Time `gorm:"default:now();index"`
	ExecutedAt       *time.Time
	CompletedAt      *time.Time
	Trades           []ArbitrageTrade `gorm:"foreignKey:OpportunityID"`
	Profit           *ArbitrageProfit `gorm:"foreignKey:OpportunityID"`
}

// TableName 指定資料表名稱
func (ArbitrageOpportunity) TableName() string {
	return "arbitrage_opportunities"
}

// IsIdentified 檢查是否已識別
func (a *ArbitrageOpportunity) IsIdentified() bool {
	return a.Status == "identified"
}

// IsExecuting 檢查是否執行中
func (a *ArbitrageOpportunity) IsExecuting() bool {
	return a.Status == "executing"
}

// IsCompleted 檢查是否已完成
func (a *ArbitrageOpportunity) IsCompleted() bool {
	return a.Status == "completed"
}

// IsFailed 檢查是否失敗
func (a *ArbitrageOpportunity) IsFailed() bool {
	return a.Status == "failed"
}

