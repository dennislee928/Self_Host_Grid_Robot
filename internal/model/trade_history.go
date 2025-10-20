package model

import "time"

// TradeHistory 交易歷史模型
type TradeHistory struct {
	ID               uint       `gorm:"primaryKey"`
	GridConfigID     uint       `gorm:"not null;index"`
	GridConfig       GridConfig `gorm:"foreignKey:GridConfigID"`
	BuyOrderID       *uint      `gorm:"index"`
	BuyOrder         *GridOrder `gorm:"foreignKey:BuyOrderID"`
	SellOrderID      *uint      `gorm:"index"`
	SellOrder        *GridOrder `gorm:"foreignKey:SellOrderID"`
	Profit           float64    `gorm:"type:decimal(20,8)"`
	ProfitPercentage float64    `gorm:"type:decimal(10,4)"`
	Fee              float64    `gorm:"type:decimal(20,8)"`
	ExecutedAt       time.Time  `gorm:"default:now();index"`
}

// TableName 指定資料表名稱
func (TradeHistory) TableName() string {
	return "trade_history"
}

// NetProfit 計算淨利潤（扣除手續費）
func (t *TradeHistory) NetProfit() float64 {
	return t.Profit - t.Fee
}

