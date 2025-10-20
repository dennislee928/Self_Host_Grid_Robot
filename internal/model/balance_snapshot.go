package model

import "time"

// BalanceSnapshot 餘額快照模型
type BalanceSnapshot struct {
	ID         uint      `gorm:"primaryKey"`
	Exchange   string    `gorm:"type:varchar(20);not null;index"`
	Asset      string    `gorm:"type:varchar(10);not null;index"`
	Free       float64   `gorm:"type:decimal(20,8);not null"`
	Locked     float64   `gorm:"type:decimal(20,8);not null"`
	Total      float64   `gorm:"type:decimal(20,8);not null"`
	SnapshotAt time.Time `gorm:"default:now();index"`
}

// TableName 指定資料表名稱
func (BalanceSnapshot) TableName() string {
	return "balance_snapshots"
}

// Available 計算可用餘額（包含安全邊際）
func (b *BalanceSnapshot) Available(safetyMargin float64) float64 {
	return b.Free * (1.0 - safetyMargin)
}

