package model

import (
	"time"
)

// GridOrder 網格訂單模型
type GridOrder struct {
	ID              uint       `gorm:"primaryKey"`
	GridConfigID    uint       `gorm:"not null;index"`
	GridConfig      GridConfig `gorm:"foreignKey:GridConfigID"`
	ExchangeOrderID string     `gorm:"type:varchar(100);index"`
	Price           float64    `gorm:"type:decimal(20,8);not null"`
	Quantity        float64    `gorm:"type:decimal(20,8);not null"`
	Side            string     `gorm:"type:varchar(10);not null"` // buy, sell
	Status          string     `gorm:"type:varchar(20);not null;index"` // pending, filled, cancelled, failed
	FilledAt        *time.Time `gorm:"type:timestamp"`
	ErrorMessage    string     `gorm:"type:text"`
	CreatedAt       time.Time  `gorm:"default:now()"`
}

// TableName 指定資料表名稱
func (GridOrder) TableName() string {
	return "grid_orders"
}

// IsBuy 判斷是否為買單
func (o *GridOrder) IsBuy() bool {
	return o.Side == "buy"
}

// IsSell 判斷是否為賣單
func (o *GridOrder) IsSell() bool {
	return o.Side == "sell"
}

// IsPending 判斷訂單是否待處理
func (o *GridOrder) IsPending() bool {
	return o.Status == "pending"
}

// IsFilled 判斷訂單是否已成交
func (o *GridOrder) IsFilled() bool {
	return o.Status == "filled"
}

// IsCancelled 判斷訂單是否已取消
func (o *GridOrder) IsCancelled() bool {
	return o.Status == "cancelled"
}

// IsFailed 判斷訂單是否失敗
func (o *GridOrder) IsFailed() bool {
	return o.Status == "failed"
}

